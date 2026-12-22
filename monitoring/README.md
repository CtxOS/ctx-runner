# Monitoring

The Prometheus scrape configuration is a placeholder for M7. The manager does not expose `/metrics` yet. Do not configure Prometheus to scrape the example endpoint until the metrics handler is implemented. Planned metrics include:

- `ctxrunner_webhook_deliveries_total{event,action,result}`
- `ctxrunner_jobs_accepted_total{repository}` (repository labels should be bounded and privacy-reviewed)
- `ctxrunner_runners_active`
- `ctxrunner_runner_provision_seconds`
- `ctxrunner_runner_exit_total{exit_code}`
- `ctxrunner_runner_cleanup_failures_total`
- `ctxrunner_github_api_errors_total{operation,status_class}`
