# Changelog

## Unreleased

- fix: release binaries are no longer built with coverage instrumentation; it was meant for e2e test builds only
- feat(chart): optional NetworkPolicy that only admits the Steadybit agent to the extension port (`networkPolicy.create` or `global.networkPolicy.create`, off by default)

## v1.2.37

### Dependency updates

- Go 1.26.0 → 1.27.0
- github.com/emicklei/go-restful/v3 v3.13.0 (removed)
- github.com/fxamacker/cbor/v2 v2.9.1 → v2.9.4
- github.com/go-openapi/jsonpointer v1.0.1 → v1.0.2
- github.com/go-openapi/jsonreference v1.0.1 → v1.0.2
- github.com/go-openapi/swag/* v0.29.2 (removed) (8 modules)
- github.com/steadybit/action-kit/go/action_kit_test v1.4.18 → v1.4.19
- golang.org/x/time v0.15.0 → v0.16.0
- k8s.io/api v0.37.4 → v0.38.0
- k8s.io/apimachinery v0.37.4 → v0.38.0
- k8s.io/kube-openapi v0.0.0-20260721132016-d427ff9ee9ad → v0.0.0-20261014044854-ca3452a79603
- k8s.io/streaming v0.37.4 → v0.38.0
- sigs.k8s.io/structured-merge-diff/v7 v7.0.1 (added)

## v1.2.36

### Dependency updates

- github.com/steadybit/action-kit/go/action_kit_test v1.4.17 → v1.4.18
- github.com/steadybit/discovery-kit/go/discovery_kit_api v1.8.0 → v1.9.0
- golang.org/x/crypto v0.59.0 → v0.60.0
- golang.org/x/net v0.63.0 → v0.64.0
- k8s.io/api v0.37.3 → v0.37.4
- k8s.io/apimachinery v0.37.3 → v0.37.4
- k8s.io/client-go v0.37.2 → v0.37.3
- k8s.io/streaming v0.37.3 → v0.37.4

## v1.2.35

- fix: "Check consumer state", "Check partitions" and "Check topic lag" fail with an error when the consumer group or topic does not exist or the name matches more than one, instead of passing without data
- fix: "Elect new partition leader" fails with an error for an unknown topic or partition, instead of continuing with empty data
- fix: the produce actions are named "Produce records per second" and "Produce total records", so the rate and the total are easier to tell apart
- fix: check and produce action descriptions name the related actions by their labels in double quotes
- fix: hints and error details state the fact or the next step directly, without "please"
- fix: texts quote values and labels with double quotes instead of single quotes
- fix: actions are grouped into the categories "Monitoring", "Resource", "State" and "Load" instead of one "Kafka" group
- fix: prefill query labels name what the query is filled with, without a leading "By" (e.g. "Prefill query with: Cluster name")
- fix: "Trigger delete records" is now "Trigger record deletion", and its run message reads naturally
- fix: the consumer group check's "State check mode" is called "Check mode", like in the monitoring checks
- fix: wording of the deny access message
- fix: sentence case for all user-visible labels, following the [wording guide](https://github.com/steadybit/extension-kit/blob/main/docs/wording.md)

### Dependency updates

- alpine 3.24 → 3.25
- github.com/cenkalti/backoff/v7 v7.0.3 (added)
- github.com/ebitengine/purego v0.11.2 (added)
- github.com/elastic/go-sysinfo v1.15.5 → v1.16.0
- github.com/getkin/kin-openapi v0.153.0 → v0.154.0
- github.com/grpc-ecosystem/grpc-gateway/v2 v2.31.0 → v2.34.0
- github.com/pierrec/lz4/v4 v4.1.33 → v4.1.34
- github.com/steadybit/action-kit/go/action_kit_sdk v1.4.3 → v1.4.4
- github.com/steadybit/discovery-kit/go/discovery_kit_sdk v1.6.0 → v1.6.1
- github.com/steadybit/extension-kit v1.13.2 → v1.13.4
- github.com/twmb/franz-go v1.22.3 → v1.22.4
- github.com/twmb/franz-go/pkg/kadm v1.20.0 → v1.20.1
- github.com/twmb/franz-go/pkg/kmsg v1.15.2 → v1.15.3
- go.opentelemetry.io/auto/sdk v1.2.1 → v1.2.2
- go.opentelemetry.io/otel/* v1.47.0 → v1.48.0 (7 modules)
- go.yaml.in/yaml/v3 v3.0.5 → v3.0.6
- golang.org/x/crypto v0.58.0 → v0.59.0
- golang.org/x/exp v0.0.0-20260908205506-85c1c2202aba → v0.0.0-20261113113407-e3970619a1a4
- golang.org/x/net v0.62.0 → v0.63.0
- golang.org/x/term v0.47.0 → v0.48.0
- google.golang.org/genproto/* v0.0.0-20260928230214-8a89bd6388cc → v0.0.0-20261202194610-22e8acf14972 (2 modules)
- google.golang.org/grpc v1.84.0 → v1.85.0

## v1.2.34

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- build(deps): bump github.com/twmb/franz-go/pkg/kmsg
- build(deps): bump k8s.io/api from 0.37.2 to 0.37.3
- build(deps): bump k8s.io/apimachinery from 0.37.2 to 0.37.3
- chore(deps): bump extension-kit to v1.13.1 and discovery-kit SDK to v1.5.1
- chore(deps): update action_kit_sdk to v1.4.3 and discovery_kit_sdk to v1.5.2
- chore(deps): update discovery_kit_sdk to v1.5.3
- chore(deps): update discovery_kit_sdk to v1.6.0
- chore: stop passing the unused token to ghcr-cleanup (#171)
- ci: run the two e2e suites in parallel jobs, outside the audit (#177)
- fix: targets no longer disappear while the extension runs its first discovery after a restart. Until that discovery has finished, the extension tells the agent that it is not ready yet instead of reporting no targets, and the agent keeps the targets it already had. Needs [agent 2.5.1](https://changelog.steadybit.com/#agent-2.5.1) or later.

## v1.2.33

- build(deps): bump alpine from 3.23 to 3.24
- build(deps): bump github.com/KimMachineGun/automemlimit
- build(deps): bump github.com/twmb/franz-go from 1.22.2 to 1.22.3
- build(deps): bump github.com/twmb/franz-go/pkg/kadm
- chore: fix helm chart description
- chore: remove invalid artifacthub.io/images annotation
- ci: CLA check with a GitHub App token (#161)
- ci: restart test environments without the deployer token (#169)
- ci: stop passing unused secrets to the shared workflow (#163)

## v1.2.32

- build(deps): bump the steadybit group with 2 updates

## v1.2.31

- build(deps): bump k8s.io/api from 0.37.1 to 0.37.2
- chore(deps): bump golang.org/x/net to v0.62.0
- feat: Kafka checks show Fail early with the other check settings; the produce actions group their parameters into "Record Content" and "Producer Behavior" (a few parameters slightly reordered), and the record value is a textarea that defaults to "test-message"
- feat: group the parameters of the produce actions
- feat: show Fail early with the other check settings
- feat: show the record value as a textarea with a default
- fix(chart): set default memory limit to 128Mi
- style: gofmt check_brokers.go

## v1.2.30

- build(deps): bump github.com/KimMachineGun/automemlimit
- build(deps): bump github.com/klauspost/compress
- build(docker): build with golang:1.27-alpine
- chore(deps): bump action_kit_test to v1.4.13 (#150)
- feat: support Kafka brokers with self-signed certificates (#149)

## v1.2.29

- build(deps): bump github.com/twmb/franz-go from 1.22.1 to 1.22.2

## v1.2.28

- chore(deps): bump golang.org/x/net to v0.61.0

## v1.2.27

- build(deps): bump github.com/twmb/franz-go from 1.22.0 to 1.22.1

## v1.2.26

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- build(deps): bump github.com/twmb/franz-go/pkg/kadm

## v1.2.25

- Add OpenTelemetry tracing support
- Update dependencies

## v1.2.24

- chore(deps): bump github.com/KimMachineGun/automemlimit from 0.7.5 to 1.0.0

## v1.2.23

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test

## v1.2.22

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- build(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_test
- build(deps): bump github.com/stretchr/testify from 1.11.1 to 1.12.1

## v1.2.21

- chore(deps): bump steadybit kits and drop Go patch pin (#135)

## v1.2.20

- build(deps): bump github.com/twmb/franz-go from 1.21.5 to 1.21.6

## v1.2.19

- feat: support filtering targets out of discovery
- fix: emit broker/consumer group check metrics immediately on Start (#132)
- fix: emit partition/lag check metrics immediately on Start (#133)

## v1.2.18

- chore(deps): update dependencies
- chore: run CI build/test on free ubuntu-latest runner (#131)

## v1.2.17

- Add a "Fail early" option to the broker, consumer group, partition and topic lag checks. When enabled, the check fails as soon as a deviating event is observed; when disabled, it keeps collecting events for the whole duration and only fails at the end of the step. The broker/consumer-group/partition checks default to fail-early (matching their previous behavior); the topic lag check defaults to fail-at-end (matching its previous behavior). Only affects the "All the time" mode of the mode-based checks.
- Merge pull request #123 from steadybit/feat/check-fail-early-option
- build(deps): bump github.com/steadybit/event-kit/go/event_kit_api
- build(deps): bump github.com/twmb/franz-go from 1.21.3 to 1.21.5
- build(deps): bump golang.org/x/crypto in /test-dataset/dummyconsumer
- chore(deps): bump go to 1.26.5 (#125)
- chore(deps): bump go-openapi/swag/loading to fix go mod tidy (#128)
- chore(deps): update dependencies
- chore: add Claude Code workflows (#122)
- chore: normalize dependabot-auto-merge workflow to the standard version (#124)
- chore: silence SonarQube finding on secrets: inherit in Claude workflows
- ci: skip build on .trivyignore.yml-only changes [skip ci]
- refactor: register extension index via exthttp.RegisterRevisionedHandler (#127)

## v1.2.16

- build(deps): bump actions/checkout from 6 to 7
- build(deps): bump github.com/steadybit/extension-kit
- chore(deps): bump golang.org/x/net to v0.55.0 (CVE-2026-39821) (#117)

## v1.2.15

- build(deps): bump github.com/twmb/franz-go from 1.21.2 to 1.21.3
- chore: update to go 1.26.4
- feat: add weekly auto patch-release workflow

## v1.2.14

- Support discovery group attribute via `STEADYBIT_EXTENSION_DISCOVERY_GROUP` env var (or `discovery.group` Helm value) — when set, the extension adds `steadybit.group=<value>` to every discovered target
- Update dependencies

## v1.2.13

- Bump Go to 1.26.3
- Update dependencies

## v1.2.12

- Bump Go to 1.26.2
- Update alpine packages in Docker image

## v1.2.11

- Bump Go to 1.25.9
- Update dependencies

## v1.2.9

- Support if-none-match for the extension list endpoint
- Fix Kafka admin client connection leak in broker config describe operations
- Retry on transient connection errors in broker config operations
- feat(chart): split image.name into image.registry + image.name
- Support global.priorityClassName
- Update dependencies

## v1.2.8

- Update dependencies

## v1.2.7

- Support multi cluster for configuration
- Breaking change: now Check Brokers needs broker targets.

## v1.2.6

- Update dependencies

## v1.2.5

- Update dependencies

## v1.2.4

- Support changing IO and network thread count values with huge increments or decrements
- Update dependencies

## v1.2.3

- Bump app version

## v1.2.2

- Bump app version

## v1.2.1

- Add cluster name to topic and consumergroup targets

## v1.2.0

- Add cluster name to broker target attributes
- Better target ID for brokers in case of multiple clusters
- Add min/max validations
- Update dependencies

## v1.1.1

- Make extension-kafka compatible with AWS MSK SCRAM-SHA-512 Auth
- Add TLS for compatibility with SASL_SSL security protocol
- Update to go 1.24
- Update dependencies

## v1.1.0

- Fix log line for check error
- Change metric colors behavior
- Change name of kafka config for certs

## v1.0.9

- Fix log line for check error
- Fix metric ID for broker check

## v1.0.8

- Add pod and container enrichment

## v1.0.7

- Fix action ID

## v1.0.6

- Add controller information to target attributes
- Add new broker check
- Add TLS connection support
- Update dependencies

## v1.0.5

- Use uid instead of name for user statement in Dockerfile
- Fix data race issue
- Update dependencies

## v1.0.0

 - Initial release
