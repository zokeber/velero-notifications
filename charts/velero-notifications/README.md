# velero-notifications

![Version: 0.1.10](https://img.shields.io/badge/Version-0.1.10-informational?style=flat-square) ![Type: application](https://img.shields.io/badge/Type-application-informational?style=flat-square) ![AppVersion: 0.0.17](https://img.shields.io/badge/AppVersion-0.0.17-informational?style=flat-square)

A Helm chart for deploying the Velero Notifications service

**Homepage:** <https://github.com/zokeber/velero-notifications>

## Maintainers

| Name | Email | Url |
| ---- | ------ | --- |
| Daniel Monagas | <daniel@monagas.io> | <https://github.com/zokeber> |

## Source Code

* <https://github.com/zokeber/velero-notifications>

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| check_interval | int | `5` | The interval, in seconds, that the controller will wait between each check of Velero backups |
| configmapLabels | object | `{}` | A set of key-value pairs that will be applied as labels to the ConfigMap resource. These labels can be used for organizational purposes, filtering, and for integration with monitoring or automation tools. |
| deploymentAnnotations | object | `{}` | A set of key-value pairs that will be added as annotations to the Deployment resource. Annotations store additional, non-identifying metadata that can be used by external tools or for debugging purposes, without affecting resource selection. |
| deploymentLabels | object | `{}` | A collection of key-value pairs to label the Deployment resource. These labels help in identifying and grouping the deployment, making it easier to manage, monitor, and apply policies across related resources. |
| email.enabled | bool | `false` | A boolean flag that indicates if email notifications are enabled |
| email.failures_only | bool | `false` | A boolean flag that specifies if email notifications should only be sent when a backup fails |
| email.from | string | `"username@gmail.com"` | The email address from which the notifications will be sent. |
| email.password | string | `"Gmail app password"` | The password (or app-specific password) for the SMTP account |
| email.smtp_port | int | `587` | The port number for the SMTP server, here set to 587 for secure connections |
| email.smtp_server | string | `"smtp.gmail.com"` | The SMTP server address used to send email notifications |
| email.to | string | `"johndoe@gmail.com"` | The recipient email address that will receive the notifications. |
| email.username | string | `"username@gmail.com"` | The username for authenticating with the SMTP server |
| image.pullPolicy | string | `"Always"` | This determines the policy for pulling the image |
| image.repository | string | `"ghcr.io/zokeber/velero-notifications"` | The repository that contains the container image |
| image.tag | string | `""` | The tag for the container image, which here is set to "latest" |
| imagePullSecretsName | string | `""` | Kubernetes secret that stores your registry credentials |
| namespace | string | `"velero"` | Specifies the Kubernetes namespace where the resources will be deployed |
| notification_prefix | string | `"[Velero] "` | A string that is prepended to all notification messages. This helps identify the context of the notifications (e.g., the Kubernetes cluster or environment) |
| podAnnotations | object | `{}` | A group of key-value pairs that will be attached as annotations to the Pods created by the Deployment. These annotations allow you to add extra metadata to your pods for purposes such as logging, monitoring, or integrating with other services. |
| resources.limits.cpu | string | `"100m"` | This value sets the maximum CPU the container can use |
| resources.limits.memory | string | `"96Mi"` | This defines the maximum memory the container is allowed to use |
| resources.requests.cpu | string | `"50m"` | This value specifies the minimum amount of CPU guaranteed to the container |
| resources.requests.memory | string | `"64Mi"` | This value specifies the minimum amount of CPU guaranteed to the container |
| slack.channel | string | `"velero-notifications"` | The Slack channel in which notifications will be posted |
| slack.enabled | bool | `false` | A boolean flag that turns Slack notifications on or off. |
| slack.failures_only | bool | `false` | A boolean flag that specifies if Slack notifications should only be sent when a backup fails |
| slack.username | string | `"Velero"` | The name that will appear as the sender of the Slack notifications |
| slack.webhook_url | string | `"https://hooks.slack.com/services/T0/B0/XX"` | The URL for the Slack webhook where notifications will be sent. This should be the URL configured in your Slack workspace for receiving messages |
| telegram.api_base_url | string | `"https://api.telegram.org"` | Telegram Bot API base URL (override only for proxies/self-hosted gateways) |
| telegram.bot_token | string | `""` | Telegram bot token used to call Bot API sendMessage |
| telegram.chat_id | string | `""` | Telegram chat ID (user, group, or channel) that receives notifications |
| telegram.enabled | bool | `false` | A boolean flag that indicates if Telegram notifications are enabled |
| telegram.failures_only | bool | `false` | A boolean flag that specifies if Telegram notifications should only be sent when a backup fails |
| verbose | bool | `true` | A boolean value that enables or disables detailed logging. When set to true, the application outputs more detailed logs for debugging and monitoring purposes |

----------------------------------------------
Autogenerated from chart metadata using [helm-docs v1.14.2](https://github.com/norwoodj/helm-docs/releases/v1.14.2)
