# Velero Notifications

[![build and push container image](https://github.com/zokeber/velero-notifications/actions/workflows/main.yaml/badge.svg)](https://github.com/zokeber/velero-notifications/actions/workflows/main.yaml)
[![Publish HELM chart](https://github.com/zokeber/velero-notifications/actions/workflows/chart.yaml/badge.svg)](https://github.com/zokeber/velero-notifications/actions/workflows/chart.yaml)
[![pages-build-deployment](https://github.com/zokeber/velero-notifications/actions/workflows/pages/pages-build-deployment/badge.svg)](https://github.com/zokeber/velero-notifications/actions/workflows/pages/pages-build-deployment)
[![Artifact Hub](https://img.shields.io/endpoint?url=https://artifacthub.io/badge/repository/zokeber-velero-notifications)](https://artifacthub.io/packages/search?repo=zokeber-velero-notifications)


## Overview
Velero Notifications is a Golang-based controller designed to monitor Velero backups in your Kubernetes cluster and send notifications via Slack, Telegram, or Email when backups complete successfully or fail. The controller uses the Kubernetes dynamic client to query backup resources, track state changes, and notify only once when a new backup is finished.

When running locally, the application uses your local kubeconfig. When deployed in-cluster, it automatically uses the in-cluster configuration.

## Features

- **Backup Monitoring:** Detects when new backups begin (`InProgress`) and notifies on completion or failure.
- **Notification Channels:** Sends notifications through Slack, Telegram, and Email.
- **Unified Notifier Interface:** Uses a shared notifier interface with a multi-notifier aggregator, so one backup event can fan out to multiple channels.
- **Customizable Configuration:** Fully configurable via a YAML file for logging, backup intervals, and notification settings.
- **Helm Chart Packaging:** Easily deployable in any Kubernetes cluster using our Helm chart.

## Usage

Velero Notifications continuously monitors Velero backups and sends notifications only when a backup that was in the InProgress state finishes (either successfully or with failure). Notifications include details such as start and completion times, progress (items backed up), warnings, and—for failed backups—the failure reason.

## Installation

### Using Helm Chart

Our Helm chart is hosted at [https://zokeber.github.io/velero-notifications/](https://zokeber.github.io/velero-notifications/). To install the chart:

1. **Add the Helm repository:**

```bash
helm repo add zokeber-velero-notifications https://zokeber.github.io/velero-notifications/
helm repo update
```

2. **Create the namespace (if not already created):**

```bash
kubectl create namespace velero
```

3. **Install the chart:**

```bash
helm install velero-notifications zokeber-velero-notifications/velero-notifications --namespace velero
```
4. **(Optional) Override default values:**

The application is configured via a values yaml file. Create a custom values file (e.g., custom-values.yaml) with your desired settings, then run:

```bash
helm upgrade velero-notifications zokeber-velero-notifications/velero-notifications --namespace velero -f custom-values.yaml
```

An example configuration from the Helm chart values file is:

```yaml
namespace: "velero"
check_interval: 60
notification_prefix: "[kubernetes-context] "
verbose: true

slack:
  enabled: false
  webhook_url: "https://hooks.slack.com/services/XXXXXXX"
  channel: "velero-notifications"
  username: "Velero"

email:
  enabled: true
  failures_only: false
  smtp_server: "smtp.gmail.com"
  smtp_port: 587
  username: "username@gmail.com"
  password: "password"
  from: "username@gmail.com"
  to: "notifications@gmail.com"

telegram:
  enabled: false
  failures_only: false
  bot_token: "123456:ABCDEF..."
  chat_id: "-1001234567890"
  api_base_url: "https://api.telegram.org"
```

Please refer to the [Helm Chart README](https://github.com/zokeber/velero-notifications/blob/main/charts/velero-notifications/README.md) to configure or override values.

## Local Config Example

The runtime configuration file is located at config/config.yaml and uses nested notification settings:

```yaml
notifications:
  notification_prefix: "[Velero]"
  slack:
    enabled: true
    failures_only: false
    webhook_url: "https://hooks.slack.com/services/T00000000/B00000000/XXXXXXXXXXXXXXXXXXXXXXXX"
    channel: "velero"
    username: "Velero"
  email:
    enabled: false
    failures_only: false
    smtp_server: ""
    smtp_port: 587
    username: ""
    password: ""
    from: ""
    to: ""
  telegram:
    enabled: false
    failures_only: false
    bot_token: ""
    chat_id: ""
    api_base_url: "https://api.telegram.org"
```

## Testing Against a Kubernetes Cluster

Use this flow to validate Slack or Telegram notifications against a real cluster.

### Prerequisites

- `kubectl` and `velero` CLI installed and configured.
- Velero installed in the target cluster (namespace `velero` by default).
- `config/config.yaml` updated with valid Slack settings (`notifications.slack.enabled`, `webhook_url`, `channel`, `username`) and/or Telegram settings (`notifications.telegram.enabled`, `bot_token`, `chat_id`).
- Webhook URLs and bot tokens should be kept secret and never committed to git.

### 1) Switch to the context where Velero is installed

```bash
kubectl config get-contexts
kubectl config use-context <your-context-with-velero>
kubectl get deployment velero -n velero
kubectl get pods -n velero
```

### 2) Run velero-notifications locally against that cluster

```bash
go run . -config config/config.yaml
```

Keep this process running to watch backup events.

### 3) Trigger a backup to generate a notification

```bash
velero backup create vn-test --include-namespaces default --wait
```

Expected result:
- A new Slack message is posted to the configured channel and/or a Telegram message is posted to the configured chat.
- The message includes status and backup details from the completed backup.

### 4) Validate and cleanup

```bash
velero backup describe vn-test --details
velero backup delete vn-test --confirm
```

If no message is sent, verify:
- `notifications.slack.enabled: true` and/or `notifications.telegram.enabled: true` in `config/config.yaml`
- `notifications.slack.failures_only` and/or `notifications.telegram.failures_only` behavior
- Velero backup phase transitions and application logs

## Contributing

We welcome contributions from the community! Please see the [CONTRIBUTING.md](CONTRIBUTING.md) file for details on our code style, branching model, and how to submit pull requests.

## License

This project is licensed under the Apache License.

## Contact

For any questions or issues, please open an issue on GitHub.

## Backup Phases

New
FailedValidation
InProgress
WaitingForPluginOperations
WaitingForPluginOperationsPartiallyFailed
Finalizing
FinalizingPartiallyFailed
Completed
PartiallyFailed
Failed
Deleting

## Build

docker build -t velero-notifications .
