# APMSIMPLEAGENT - Phase 1

Plateforme de monitoring orientee evenements avec un agent externe en Go.

## 1) Role de l'agent externe

Un agent externe est un processus independant qui observe l'hote et les processus sans etre embarque dans l'application cible.

- Isolation forte: aucun impact de lifecycle JVM sur l'agent.
- Genericite: peut observer n'importe quel process (pas seulement Java).
- Robustesse: en cas de panne de l'application cible, l'agent continue.
- Flux asynchrone: l'agent emet des evenements vers Kafka en temps reel.

## 2) Architecture globale

- Agent Go externe -> Kafka (bus central et source de verite) -> Backend Spring Boot (phase future, non implemente ici).
- Pour cette phase, la seule sortie de l'agent est Kafka.
- Le backend est decouple et sera ajoute plus tard en consommateur Kafka.

## 3) Architecture interne minimale de l'agent

- `SystemMetricsCollector`: CPU global, memoire, load average, disque.
- `ProcessScanner`: detection automatique d'un process via pattern (`TARGET_PROCESS_PATTERN`), sans PID configure.
- `ProcessMetricsCollector`: CPU process, RSS, threads, uptime.
- `KafkaProducer`: publication asynchrone fire-and-forget, erreurs logguees sans arret.
- `Runner`: boucle periodique simple, tolerance aux erreurs/panics.

## 4) Modele d'evenement generique

```json
{
  "timestamp": "2026-04-23T09:00:00Z",
  "host": "docker-agent",
  "source": "external-agent",
  "processId": 1234,
  "type": "process.metrics",
  "metrics": {
    "cpuPercent": 1.2,
    "memoryRss": 45678592,
    "threads": 24,
    "uptimeSec": 128.2
  }
}
```

`type` vaut `system.metrics` ou `process.metrics`.

## 5) Structure du projet

- `agent-go/cmd/agent/main.go`
- `agent-go/internal/config/config.go`
- `agent-go/internal/collector/system_metrics_collector.go`
- `agent-go/internal/collector/process_scanner.go`
- `agent-go/internal/collector/process_metrics_collector.go`
- `agent-go/internal/event/event.go`
- `agent-go/internal/publisher/kafka_producer.go`
- `agent-go/internal/agent/runner.go`
- `agent-go/Dockerfile`
- `docker-compose.yml`

## 6) Demarrage

```powershell
docker compose up --build -d
```

Voir les logs de l'agent:

```powershell
docker compose logs -f agent
```

## 7) Verification des evenements dans Kafka

Option simple:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\verify-kafka.ps1
```

Ou en direct:

```powershell
docker compose exec kafka kafka-console-consumer.sh --bootstrap-server kafka:9092 --topic monitoring.events --from-beginning --max-messages 10
```

## Variables de configuration de l'agent

- `KAFKA_BROKERS` (defaut: `kafka:9092`)
- `KAFKA_TOPIC` (defaut: `monitoring.events`)
- `COLLECTION_INTERVAL_SECONDS` (defaut: `5`)
- `TARGET_PROCESS_PATTERN` (defaut: `java`)
- `HOST_ID` (optionnel)

## EVOLUTION FUTURE

- Retry backoff cible pour la publication Kafka.
- Convention de schema (Avro/Protobuf + schema registry).
- Enrichissement metadata (env, datacenter, tags).
- Detection multi-process avec correlation.

