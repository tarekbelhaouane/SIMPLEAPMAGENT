$ErrorActionPreference = "Stop"

Write-Host "Consommation de 10 evenements depuis le topic monitoring.events..."
docker compose exec kafka kafka-console-consumer.sh --bootstrap-server kafka:9092 --topic monitoring.events --from-beginning --max-messages 10

