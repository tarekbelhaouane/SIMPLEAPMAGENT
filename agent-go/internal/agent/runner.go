package agent

import (
	"log"
	"os"
	"time"

	"apmsimpleagent/agent-go/internal/collector"
	"apmsimpleagent/agent-go/internal/config"
	"apmsimpleagent/agent-go/internal/event"
	"apmsimpleagent/agent-go/internal/publisher"
)

type Runner struct {
	cfg              config.Config
	host             string
	systemCollector  *collector.SystemMetricsCollector
	scanner          *collector.ProcessScanner
	processCollector *collector.ProcessMetricsCollector
	producer         *publisher.KafkaProducer
}

func NewRunner(cfg config.Config) (*Runner, error) {
	scanner, err := collector.NewProcessScanner(cfg.TargetPattern)
	if err != nil {
		return nil, err
	}

	host := cfg.HostOverride
	if host == "" {
		host, _ = os.Hostname()
	}
	if host == "" {
		host = "unknown-host"
	}

	return &Runner{
		cfg:              cfg,
		host:             host,
		systemCollector:  collector.NewSystemMetricsCollector(),
		scanner:          scanner,
		processCollector: collector.NewProcessMetricsCollector(),
		producer:         publisher.NewKafkaProducer(cfg.KafkaBrokers, cfg.KafkaTopic),
	}, nil
}

func (r *Runner) RunForever() {
	defer safeRecover("runner")
	defer func() {
		if err := r.producer.Close(); err != nil {
			log.Printf("kafka close error: %v", err)
		}
	}()

	ticker := time.NewTicker(r.cfg.CollectionEvery)
	defer ticker.Stop()

	log.Printf("agent started: topic=%s brokers=%v pattern=%s every=%s", r.cfg.KafkaTopic, r.cfg.KafkaBrokers, r.cfg.TargetPattern, r.cfg.CollectionEvery)

	for {
		r.safeCollectAndPublish()
		<-ticker.C
	}
}

func (r *Runner) safeCollectAndPublish() {
	defer safeRecover("collect-cycle")

	sysMetrics, err := r.systemCollector.Collect()
	if err != nil {
		log.Printf("system collect error: %v", err)
	} else {
		r.producer.PublishAsync(event.NewSystemEvent(r.host, sysMetrics))
	}

	proc, err := r.scanner.Detect()
	if err != nil {
		log.Printf("process detect error: %v", err)
		return
	}
	if proc == nil {
		log.Printf("process not found for pattern: %s", r.cfg.TargetPattern)
		return
	}

	pid := proc.Pid
	procMetrics, err := r.processCollector.Collect(proc)
	if err != nil {
		log.Printf("process collect error pid=%d: %v", pid, err)
		return
	}

	r.producer.PublishAsync(event.NewProcessEvent(r.host, pid, procMetrics))
}

func safeRecover(scope string) {
	if r := recover(); r != nil {
		log.Printf("panic recovered [%s]: %v", scope, r)
	}
}

