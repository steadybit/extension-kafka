// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2025 Steadybit GmbH

package extkafka

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/steadybit/action-kit/go/action_kit_sdk"
	"github.com/steadybit/extension-kafka/config"
	extension_kit "github.com/steadybit/extension-kit"
	"github.com/steadybit/extension-kit/extbuild"
	"github.com/steadybit/extension-kit/extutil"
	"github.com/twmb/franz-go/pkg/kadm"
)

type ConsumerGroupCheckAction struct{}

type ConsumerGroupCheckState struct {
	ConsumerGroupName string
	TopicName         string
	End               time.Time
	ExpectedState     []string
	StateCheckMode    string
	StateCheckSuccess bool
	FailEarly         bool
	// DeviationSeen and DeviationTitle are used in 'fail at end' mode (FailEarly = false) to remember
	// that a deviating state was observed during the step so the failure can be reported once the step ends.
	DeviationSeen  bool
	DeviationTitle string
	BrokerHosts    []string
	ClusterName    string // Cluster name for multi-cluster support
}

// Make sure action implements all required interfaces
var (
	_ action_kit_sdk.Action[ConsumerGroupCheckState]           = (*ConsumerGroupCheckAction)(nil)
	_ action_kit_sdk.ActionWithStatus[ConsumerGroupCheckState] = (*ConsumerGroupCheckAction)(nil)
)

func NewConsumerGroupCheckAction() action_kit_sdk.Action[ConsumerGroupCheckState] {
	return &ConsumerGroupCheckAction{}
}

func (m *ConsumerGroupCheckAction) NewEmptyState() ConsumerGroupCheckState {
	return ConsumerGroupCheckState{}
}

func (m *ConsumerGroupCheckAction) Describe() action_kit_api.ActionDescription {
	return action_kit_api.ActionDescription{
		Id:          fmt.Sprintf("%s.check", kafkaConsumerTargetId),
		Label:       "Check consumer state",
		Description: "Monitor consumer group state transitions (Stable, Dead, Rebalancing) during an experiment. For broker-level monitoring, use \"Check brokers\". For topic partition changes, use \"Check partitions\".",
		Version:     extbuild.GetSemverVersionStringOrUnknown(),
		Icon:        new(kafkaIcon),
		TargetSelection: new(action_kit_api.TargetSelection{
			TargetType:          kafkaConsumerTargetId,
			QuantityRestriction: extutil.Ptr(action_kit_api.QuantityRestrictionAll),
			SelectionTemplates: new([]action_kit_api.TargetSelectionTemplate{
				{
					Label:       "Consumer group name",
					Description: new("Find consumer group by cluster and name"),
					Query:       "kafka.cluster.name=\"\" AND kafka.consumer-group.name=\"\"",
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
				Description:  new("How long the check runs. Consumer group state is polled continuously for this duration."),
				Type:         action_kit_api.ActionParameterTypeDuration,
				DefaultValue: new("30s"),
				Required:     new(true),
			},
			{
				Name:        "expectedStateList",
				Label:       "Expected state list",
				Description: new("Which consumer group states to expect. The check succeeds if the group is in any of the selected states. This parameter is specific to consumer group checks — for topic partition checks, use \"Expected changes\" instead."),
				Type:        action_kit_api.ActionParameterTypeStringArray,
				Options: new([]action_kit_api.ParameterOption{
					action_kit_api.ExplicitParameterOption{
						Label: "Unknown",
						Value: "Unknown",
					},
					action_kit_api.ExplicitParameterOption{
						Label: "PreparingRebalance",
						Value: "PreparingRebalance",
					},
					action_kit_api.ExplicitParameterOption{
						Label: "CompletingRebalance",
						Value: "CompletingRebalance",
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Stable",
						Value: "Stable",
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Dead",
						Value: "Dead",
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Empty",
						Value: "Empty",
					},
				}),
				Required: new(false),
			},
			{
				Name:         "stateCheckMode",
				Label:        "Check mode",
				Description:  new("How the expected state is evaluated. \"All the time\": every poll must match. \"At least once\": match once during the duration. Note: partition checks use \"Change check mode\" instead."),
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
				Description:  new("If enabled, the check fails as soon as a deviating state is observed. If disabled, the check keeps collecting events for the whole duration and only fails at the end of the step. Only affects the \"All the time\" mode; \"At least once\" can only be evaluated at the end of the step."),
				Type:         action_kit_api.ActionParameterTypeBoolean,
				DefaultValue: new("true"),
				Required:     new(false),
			},
		},
		Widgets: new([]action_kit_api.Widget{
			action_kit_api.StateOverTimeWidget{
				Type:  action_kit_api.ComSteadybitWidgetStateOverTime,
				Title: "Kafka consumer group state",
				Identity: action_kit_api.StateOverTimeWidgetIdentityConfig{
					From: "kafka.consumer-group.name",
				},
				Label: action_kit_api.StateOverTimeWidgetLabelConfig{
					From: "kafka.consumer-group.name",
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
			CallInterval: new("1s"),
		}),
	}
}

func (m *ConsumerGroupCheckAction) Prepare(_ context.Context, state *ConsumerGroupCheckState, request action_kit_api.PrepareActionRequestBody) (*action_kit_api.PrepareResult, error) {
	if len(request.Target.Attributes["kafka.consumer-group.name"]) == 0 {
		return nil, fmt.Errorf("the target is missing the kafka.consumer-group.name attribute")
	}

	duration := request.Config["duration"].(float64)
	end := time.Now().Add(time.Millisecond * time.Duration(duration))

	var expectedState []string
	if request.Config["expectedStateList"] != nil {
		expectedState = extutil.ToStringArray(request.Config["expectedStateList"])
	}

	var stateCheckMode string
	if request.Config["stateCheckMode"] != nil {
		stateCheckMode = fmt.Sprintf("%v", request.Config["stateCheckMode"])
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

	state.ConsumerGroupName = request.Target.Attributes["kafka.consumer-group.name"][0]
	state.ClusterName = clusterName
	state.BrokerHosts = strings.Split(clusterConfig.SeedBrokers, ",")
	state.End = end
	state.ExpectedState = expectedState
	state.StateCheckMode = stateCheckMode

	return nil, nil
}

func (m *ConsumerGroupCheckAction) Start(ctx context.Context, state *ConsumerGroupCheckState) (*action_kit_api.StartResult, error) {
	statusResult, err := ConsumerGroupCheckStatus(ctx, state)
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

func (m *ConsumerGroupCheckAction) Status(ctx context.Context, state *ConsumerGroupCheckState) (*action_kit_api.StatusResult, error) {
	return ConsumerGroupCheckStatus(ctx, state)
}

func ConsumerGroupCheckStatus(ctx context.Context, state *ConsumerGroupCheckState) (*action_kit_api.StatusResult, error) {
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

	groups, err := client.DescribeGroups(ctx, state.ConsumerGroupName)
	if err != nil {
		return nil, new(extension_kit.ToError(fmt.Sprintf("Failed to retrieve consumer groups from Kafka for name %s", state.ConsumerGroupName), err))
	}

	if len(groups.Sorted()) == 0 {
		return nil, new(extension_kit.ToError(fmt.Sprintf("Consumer group %s not found in Kafka.", state.ConsumerGroupName), nil))
	} else if len(groups.Sorted()) > 1 {
		return nil, new(extension_kit.ToError(fmt.Sprintf("More than one consumer group found in Kafka for name %s.", state.ConsumerGroupName), nil))
	}
	group := groups.Sorted()[0]

	completed := now.After(state.End)
	var checkError *action_kit_api.ActionKitError

	if len(state.ExpectedState) > 0 {
		if state.StateCheckMode == stateCheckModeAllTheTime {
			if !slices.Contains(state.ExpectedState, group.State) {
				if state.FailEarly {
					// Fail as soon as a deviating state is observed (present tense - it is deviating now).
					checkError = new(action_kit_api.ActionKitError{
						Title: fmt.Sprintf("Consumer group \"%s\" has state \"%s\" whereas \"%s\" is expected",
							group.Group,
							group.State,
							state.ExpectedState),
						Status: extutil.Ptr(action_kit_api.Failed),
					})
				} else {
					// Keep collecting events and remember the deviation to report it at the end of the
					// step (past tense - the state may have recovered by the time this is reported).
					// Keep the first-seen deviation rather than letting a later one overwrite it.
					state.DeviationSeen = true
					if state.DeviationTitle == "" {
						state.DeviationTitle = fmt.Sprintf("Consumer group \"%s\" had state \"%s\" whereas \"%s\" is expected",
							group.Group,
							group.State,
							state.ExpectedState)
					}
				}
			}
			if !state.FailEarly && completed && state.DeviationSeen {
				checkError = new(action_kit_api.ActionKitError{
					Title:  state.DeviationTitle,
					Status: extutil.Ptr(action_kit_api.Failed),
				})
			}
		} else if state.StateCheckMode == stateCheckModeAtLeastOnce {
			if slices.Contains(state.ExpectedState, group.State) {
				state.StateCheckSuccess = true
			}
			if completed && !state.StateCheckSuccess {
				checkError = new(action_kit_api.ActionKitError{
					Title: fmt.Sprintf("Consumer group \"%s\" didn't have status \"%s\" at least once",
						group.Group,
						state.ExpectedState),
					Status: extutil.Ptr(action_kit_api.Failed),
				})
			}
		}
	}

	metrics := []action_kit_api.Metric{
		*toConsumerGroupMetric(group, now),
	}

	return &action_kit_api.StatusResult{
		Completed: completed,
		Error:     checkError,
		Metrics:   new(metrics),
	}, nil
}

func toConsumerGroupMetric(group kadm.DescribedGroup, now time.Time) *action_kit_api.Metric {
	var tooltip string
	var state string

	tooltip = fmt.Sprintf("Consumer group state is: %s", group.State)
	if group.State == "Stable" {
		state = "success"
	} else if group.State == "Empty" {
		state = "warn"
	} else if group.State == "PreparingRebalance" {
		state = "warn"
	} else if group.State == "Dead" {
		state = "danger"
	}

	return new(action_kit_api.Metric{
		Name: new("kafka_consumer_group_state"),
		Metric: map[string]string{
			"kafka.consumer-group.name": group.Group,
			"url":                       "",
			"state":                     state,
			"tooltip":                   tooltip,
		},
		Timestamp: now,
		Value:     0,
	})
}
