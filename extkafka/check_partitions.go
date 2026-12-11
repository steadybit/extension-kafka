// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2025 Steadybit GmbH

package extkafka

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/steadybit/action-kit/go/action_kit_sdk"
	"github.com/steadybit/extension-kafka/config"
	extension_kit "github.com/steadybit/extension-kit"
	"github.com/steadybit/extension-kit/extbuild"
	"github.com/steadybit/extension-kit/extutil"
)

type PartitionsCheckAction struct{}

type PartitionsCheckState struct {
	TopicName               string
	PreviousReplicas        map[int32][]int32
	PreviousInSyncReplicas  map[int32][]int32
	PreviousOfflineReplicas map[int32][]int32
	PreviousLeader          map[int32]int32
	End                     time.Time
	ExpectedChanges         []string
	StateCheckMode          string
	StateCheckSuccess       bool
	FailEarly               bool
	// DeviationSeen and DeviationTitle are used in 'fail at end' mode (FailEarly = false) to remember
	// that a deviating change was observed during the step so the failure can be reported once the step ends.
	DeviationSeen   bool
	DeviationTitle  string
	DeviationDetail string
	BrokerHosts     []string
	ClusterName     string // Cluster name for multi-cluster support
}

const (
	LeaderChanged          = "leader changed"
	ReplicasChanged        = "replicas changed"
	OfflineReplicasChanged = "offline replicas changed"
	InSyncReplicasChanged  = "in sync replicas changed"
)

// Make sure action implements all required interfaces
var (
	_ action_kit_sdk.Action[PartitionsCheckState]           = (*PartitionsCheckAction)(nil)
	_ action_kit_sdk.ActionWithStatus[PartitionsCheckState] = (*PartitionsCheckAction)(nil)
)

func NewPartitionsCheckAction() action_kit_sdk.Action[PartitionsCheckState] {
	return &PartitionsCheckAction{}
}

func (m *PartitionsCheckAction) NewEmptyState() PartitionsCheckState {
	return PartitionsCheckState{}
}

func (m *PartitionsCheckAction) Describe() action_kit_api.ActionDescription {
	return action_kit_api.ActionDescription{
		Id:          fmt.Sprintf("%s.check-partitions", kafkaTopicTargetId),
		Label:       "Check partitions",
		Description: "Monitor topic partition changes (leader elections, replica and in-sync-replica changes, offline replicas) during an experiment. Uses the \"Change check mode\" and \"Expected changes\" parameters — not \"Check mode\" (that belongs to \"Check consumer state\").",
		Version:     extbuild.GetSemverVersionStringOrUnknown(),
		Icon:        new(kafkaIcon),
		TargetSelection: new(action_kit_api.TargetSelection{
			TargetType:          kafkaTopicTargetId,
			QuantityRestriction: extutil.Ptr(action_kit_api.QuantityRestrictionAll),
			SelectionTemplates: new([]action_kit_api.TargetSelectionTemplate{
				{
					Label:       "Topic name",
					Description: new("Find topic group by cluster and name"),
					Query:       "kafka.cluster.name=\"\" AND kafka.topic.name=\"\"",
				},
			}),
		}),
		Technology:  new("Kafka"),
		Category:    new("Monitoring"),
		Kind:        action_kit_api.Check,
		TimeControl: action_kit_api.TimeControlInternal,
		Parameters: []action_kit_api.ActionParameter{
			{
				Name:         "duration",
				Label:        "Duration",
				Description:  new("How long the check runs. Partition metadata is polled continuously for this duration."),
				Type:         action_kit_api.ActionParameterTypeDuration,
				DefaultValue: new("30s"),
				Required:     new(true),
			},
			{
				Name:        "expectedChanges",
				Label:       "Expected changes",
				Description: new("Which partition-level changes to watch for. If left empty, any partition change triggers the check. This parameter is specific to partition checks — consumer group checks use \"Expected state list\" instead."),
				Type:        action_kit_api.ActionParameterTypeStringArray,
				Options: new([]action_kit_api.ParameterOption{
					action_kit_api.ExplicitParameterOption{
						Label: "New leader elected",
						Value: LeaderChanged,
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Replicas changed",
						Value: ReplicasChanged,
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Offline replicas changed",
						Value: OfflineReplicasChanged,
					},
					action_kit_api.ExplicitParameterOption{
						Label: "In-sync replicas changed",
						Value: InSyncReplicasChanged,
					},
				}),
				Required: new(false),
			},
			{
				Name:         "changeCheckMode",
				Label:        "Change check mode",
				Description:  new("How the expected changes are evaluated. \"All the time\" means every poll must detect the change. \"At least once\" means the change must be observed at least once during the duration."),
				Type:         action_kit_api.ActionParameterTypeString,
				DefaultValue: new(stateCheckModeAllTheTime),
				Options: new([]action_kit_api.ParameterOption{
					action_kit_api.ExplicitParameterOption{
						Label: "All the time",
						Value: stateCheckModeAllTheTime,
					},
					action_kit_api.ExplicitParameterOption{
						Label: "At least once",
						Value: stateCheckModeAtLeastOnce,
					},
				}),
				Required: new(true),
			},
			{
				Name:         "failEarly",
				Label:        "Fail early",
				Description:  new("If enabled, the check fails as soon as a deviating change is observed. If disabled, the check keeps collecting events for the whole duration and only fails at the end of the step. Only affects the \"All the time\" mode; \"At least once\" can only be evaluated at the end of the step."),
				Type:         action_kit_api.ActionParameterTypeBoolean,
				DefaultValue: new("true"),
				Required:     new(false),
			},
		},
		Widgets: new([]action_kit_api.Widget{
			action_kit_api.StateOverTimeWidget{
				Type:  action_kit_api.ComSteadybitWidgetStateOverTime,
				Title: "Kafka topic changes",
				Identity: action_kit_api.StateOverTimeWidgetIdentityConfig{
					From: "kafka.topic.name",
				},
				Label: action_kit_api.StateOverTimeWidgetLabelConfig{
					From: "kafka.topic.name",
				},
				State: action_kit_api.StateOverTimeWidgetStateConfig{
					From: "state",
				},
				Tooltip: action_kit_api.StateOverTimeWidgetTooltipConfig{
					From: "tooltip",
				},
				Url: new(action_kit_api.StateOverTimeWidgetUrlConfig{
					From: new("url"),
				}),
				Value: new(action_kit_api.StateOverTimeWidgetValueConfig{
					Hide: new(true),
				}),
			},
		}),
		Status: new(action_kit_api.MutatingEndpointReferenceWithCallInterval{
			CallInterval: new("2s"),
		}),
	}
}

func (m *PartitionsCheckAction) Prepare(_ context.Context, state *PartitionsCheckState, request action_kit_api.PrepareActionRequestBody) (*action_kit_api.PrepareResult, error) {
	if len(request.Target.Attributes["kafka.topic.name"]) == 0 {
		return nil, fmt.Errorf("the target is missing the kafka.topic.name attribute")
	}
	state.TopicName = extutil.MustHaveValue(request.Target.Attributes, "kafka.topic.name")[0]

	duration := request.Config["duration"].(float64)
	end := time.Now().Add(time.Millisecond * time.Duration(duration))

	var expectedState []string
	if request.Config["expectedChanges"] != nil {
		expectedState = extutil.ToStringArray(request.Config["expectedChanges"])
	}

	var stateCheckMode string
	if request.Config["changeCheckMode"] != nil {
		stateCheckMode = fmt.Sprintf("%v", request.Config["changeCheckMode"])
	}

	// Default to failing early to preserve the previous behavior for experiments that don't set this parameter.
	state.FailEarly = true
	if request.Config["failEarly"] != nil {
		state.FailEarly = extutil.ToBool(request.Config["failEarly"])
	}

	// Get cluster name from target
	clusterName := extutil.MustHaveValue(request.Target.Attributes, "kafka.cluster.name")[0]
	clusterConfig, err := config.GetClusterConfig(clusterName)
	if err != nil {
		return nil, fmt.Errorf("failed to get cluster config: %w", err)
	}

	state.ClusterName = clusterName
	state.BrokerHosts = strings.Split(clusterConfig.SeedBrokers, ",")
	state.End = end
	state.ExpectedChanges = expectedState
	state.StateCheckMode = stateCheckMode
	state.PreviousInSyncReplicas = make(map[int32][]int32)
	state.PreviousReplicas = make(map[int32][]int32)
	state.PreviousOfflineReplicas = make(map[int32][]int32)
	state.PreviousLeader = make(map[int32]int32)

	return nil, nil
}

func (m *PartitionsCheckAction) Start(ctx context.Context, state *PartitionsCheckState) (*action_kit_api.StartResult, error) {
	statusResult, err := TopicCheckStatus(ctx, state)
	if statusResult == nil {
		return nil, err
	}
	return &action_kit_api.StartResult{
		Artifacts: statusResult.Artifacts,
		Error:     statusResult.Error,
		Messages:  statusResult.Messages,
		Metrics:   statusResult.Metrics,
	}, err
}

func (m *PartitionsCheckAction) Status(ctx context.Context, state *PartitionsCheckState) (*action_kit_api.StatusResult, error) {
	return TopicCheckStatus(ctx, state)
}

func TopicCheckStatus(ctx context.Context, state *PartitionsCheckState) (*action_kit_api.StatusResult, error) {
	now := time.Now()

	clusterConfig, err := config.GetClusterConfig(state.ClusterName)
	if err != nil {
		return nil, fmt.Errorf("failed to get cluster config: %w", err)
	}

	client, err := createNewAdminClientWithConfig(state.BrokerHosts, clusterConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize kafka client: %s", err.Error())
	}
	defer client.Close()

	topics, err := client.ListTopics(ctx, state.TopicName)
	if err != nil {
		return nil, new(extension_kit.ToError(fmt.Sprintf("Failed to retrieve topics from Kafka for name %s", state.TopicName), err))
	}

	if len(topics.Sorted()) == 0 {
		return nil, new(extension_kit.ToError(fmt.Sprintf("Topic %s not found in Kafka.", state.TopicName), nil))
	} else if len(topics.Sorted()) > 1 {
		return nil, new(extension_kit.ToError(fmt.Sprintf("More than one topic found in Kafka for name %s.", state.TopicName), nil))
	}
	topicDetail := topics.Sorted()[0]
	// Kafka answers an unknown topic with one entry carrying UNKNOWN_TOPIC_OR_PARTITION.
	if topicDetail.Err != nil {
		return nil, new(extension_kit.ToError(fmt.Sprintf("Failed to describe topic %s in Kafka: %s", state.TopicName, topicDetail.Err.Error()), topicDetail.Err))
	}

	completed := now.After(state.End)
	var checkError *action_kit_api.ActionKitError

	// Check for changes
	changes := make(map[string][]string)
	for _, p := range topicDetail.Partitions.Sorted() {
		if previousReplicas, ok := state.PreviousReplicas[p.Partition]; ok {
			if !slices.Equal(previousReplicas, p.Replicas) {
				changes[ReplicasChanged] = append(changes[ReplicasChanged], fmt.Sprintf("previous: %v,actual: %v", previousReplicas, p.Replicas))
				state.PreviousReplicas[p.Partition] = p.Replicas
			}
		} else {
			state.PreviousReplicas[p.Partition] = p.Replicas
		}

		if previousISR, ok := state.PreviousInSyncReplicas[p.Partition]; ok {
			if !slices.Equal(previousISR, p.ISR) {
				changes[InSyncReplicasChanged] = append(changes[InSyncReplicasChanged], fmt.Sprintf("previous: %v,actual: %v", previousISR, p.ISR))
				state.PreviousInSyncReplicas[p.Partition] = p.ISR
			}
		} else {
			state.PreviousInSyncReplicas[p.Partition] = p.ISR
		}

		if previousOffline, ok := state.PreviousOfflineReplicas[p.Partition]; ok {
			if !slices.Equal(previousOffline, p.OfflineReplicas) {
				changes[OfflineReplicasChanged] = append(changes[OfflineReplicasChanged], fmt.Sprintf("previous: %v,actual: %v", previousOffline, p.OfflineReplicas))
				state.PreviousOfflineReplicas[p.Partition] = p.OfflineReplicas
			}
		} else {
			state.PreviousOfflineReplicas[p.Partition] = p.OfflineReplicas
		}

		if previousLeader, ok := state.PreviousLeader[p.Partition]; ok {
			if previousLeader != p.Leader {
				changes[LeaderChanged] = append(changes[LeaderChanged], fmt.Sprintf("previous: %v,actual: %v", previousLeader, p.Leader))
				state.PreviousLeader[p.Partition] = p.Leader
			}
		} else {
			state.PreviousLeader[p.Partition] = p.Leader
		}
	}

	keys := make([]string, 0, len(changes))
	for k := range changes {
		keys = append(keys, k)
	}

	if len(state.ExpectedChanges) > 0 {
		if state.StateCheckMode == stateCheckModeAllTheTime {
			for _, c := range keys {
				if !slices.Contains(state.ExpectedChanges, c) {
					if state.FailEarly {
						// Fail as soon as a deviating change is observed (present tense - it is deviating now).
						checkError = new(action_kit_api.ActionKitError{
							Title: fmt.Sprintf("Topic \"%s\" has an unexpected change \"%s\" whereas \"%s\" is expected",
								state.TopicName,
								c,
								state.ExpectedChanges),
							Detail: new(fmt.Sprintf("Change(s): %v", changes[c])),
							Status: extutil.Ptr(action_kit_api.Failed),
						})
					} else {
						// Keep collecting events and remember the deviation to report it at the end of the
						// step (past tense - the topic may have recovered by the time this is reported).
						// Keep the first-seen deviation rather than letting a later one overwrite it.
						state.DeviationSeen = true
						if state.DeviationTitle == "" {
							state.DeviationTitle = fmt.Sprintf("Topic \"%s\" had an unexpected change \"%s\" whereas \"%s\" is expected",
								state.TopicName,
								c,
								state.ExpectedChanges)
							state.DeviationDetail = fmt.Sprintf("Change(s): %v", changes[c])
						}
					}
				}
			}
			if !state.FailEarly && completed && state.DeviationSeen {
				checkError = new(action_kit_api.ActionKitError{
					Title:  state.DeviationTitle,
					Detail: extutil.Ptr(state.DeviationDetail),
					Status: extutil.Ptr(action_kit_api.Failed),
				})
			}
		} else if state.StateCheckMode == stateCheckModeAtLeastOnce {
			for _, c := range keys {
				if slices.Contains(state.ExpectedChanges, c) {
					state.StateCheckSuccess = true
				}
			}

			if completed && !state.StateCheckSuccess {
				checkError = new(action_kit_api.ActionKitError{
					Title: fmt.Sprintf("Topic \"%s\" didn't have the expected changes \"%s\" at least once",
						state.TopicName,
						state.ExpectedChanges),
					Status: extutil.Ptr(action_kit_api.Failed),
				})
			}
		}
	}

	metrics := []action_kit_api.Metric{
		*toTopicChangeMetric(state.TopicName, state.ExpectedChanges, keys, changes, now),
	}

	return &action_kit_api.StatusResult{
		Completed: completed,
		Error:     checkError,
		Metrics:   new(metrics),
	}, nil
}

func toTopicChangeMetric(topicName string, expectedChanges []string, changesNames []string, changes map[string][]string, now time.Time) *action_kit_api.Metric {
	var tooltip string
	var state string

	if len(changes) > 0 {
		var recap strings.Builder
		recap.WriteString("PARTITION ACTIVITY")
		for k, v := range changes {
			recap.WriteString("\n" + k + ":\n")
			recap.WriteString(strings.Join(v, "\n"))
		}

		tooltip = recap.String()

		sort.Strings(expectedChanges)
		sort.Strings(changesNames)

		for _, change := range changesNames {
			if slices.Contains(expectedChanges, change) {
				state = "success"
			} else {
				state = "danger"
			}
		}
	} else {
		tooltip = "No changes"
		state = "info"
	}

	return new(action_kit_api.Metric{
		Name: new("kafka_consumer_group_state"),
		Metric: map[string]string{
			"kafka.topic.name": topicName,
			"url":              "",
			"state":            state,
			"tooltip":          tooltip,
		},
		Timestamp: now,
		Value:     0,
	})
}
