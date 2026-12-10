// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2025 Steadybit GmbH

package extkafka

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/steadybit/extension-kafka/config"
	extension_kit "github.com/steadybit/extension-kit"
	"github.com/steadybit/extension-kit/extutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kfake"
)

func TestNewProduceMessageActionPeriodically_Describe(t *testing.T) {
	action := produceMessageActionPeriodically{}

	description := action.Describe()

	assert.Equal(t, "Produce records per second", description.Label)
	assert.Equal(t, "Produce records to a topic at a constant rate (records per second) for the attack duration. For producing a fixed total number of records, use \"Produce total records\" instead.", description.Description)
	assert.Equal(t, kafkaTopicTargetId, description.TargetSelection.TargetType)
}

func TestNewProduceMessageActionPeriodically_Prepare(t *testing.T) {
	// Initialize cluster configuration for test
	config.SetClustersForTest(map[string]*config.ClusterConfig{
		"test-cluster": {
			SeedBrokers: "localhost:9092",
		},
	})

	action := produceMessageActionPeriodically{}

	tests := []struct {
		name        string
		requestBody action_kit_api.PrepareActionRequestBody
		wantedError error
		wantedState *KafkaBrokerAttackState
	}{
		{
			name: "Should return config",
			requestBody: extutil.JsonMangle(action_kit_api.PrepareActionRequestBody{
				Target: &action_kit_api.Target{
					Attributes: map[string][]string{
						"kafka.topic.name":   {"steadybit"},
						"kafka.cluster.name": {"test-cluster"},
					},
				},
				Config: map[string]any{
					"recordsPerSecond": 1,
					"maxConcurrent":    2,
					"recordKey":        "steadybit5",
					"recordValue":      "test5",
					"recordHeaders": []any{
						map[string]any{"key": "test", "value": "test"},
					},
					"duration": 10000,
				},
				ExecutionId: uuid.New(),
			}),
			wantedState: &KafkaBrokerAttackState{
				ConsumerGroup:            "",
				Topic:                    "steadybit",
				RecordKey:                "steadybit5",
				RecordValue:              "test5",
				MaxConcurrent:            2,
				DelayBetweenRequestsInMS: 1000,
				RecordHeaders:            map[string]string{"test": "test"},
			},
		},
		{
			name: "Should return error",
			requestBody: extutil.JsonMangle(action_kit_api.PrepareActionRequestBody{
				Target: &action_kit_api.Target{
					Attributes: map[string][]string{},
				},
				Config: map[string]any{
					"recordsPerSecond": 1,
					"maxConcurrent":    2,
					"recordKey":        "steadybit5",
					"recordValue":      "test5",
					"recordHeaders": []any{
						map[string]any{"key": "test", "value": "test"},
					},
					"duration": 10000,
				},
				ExecutionId: uuid.New(),
			}),
			wantedError: extension_kit.ToError("the target is missing the kafka.topic.name attribute", nil),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			//Given
			state := action.NewEmptyState()
			request := tt.requestBody

			//When
			_, err := action.Prepare(t.Context(), &state, request)

			//Then
			if tt.wantedError != nil {
				assert.EqualError(t, err, tt.wantedError.Error())
			}
			if tt.wantedState != nil {
				assert.NoError(t, err)
				assert.NoError(t, err)
				assert.Equal(t, tt.wantedState.RecordHeaders, state.RecordHeaders)
				assert.Equal(t, tt.wantedState.MaxConcurrent, state.MaxConcurrent)
				assert.Equal(t, tt.wantedState.DelayBetweenRequestsInMS, state.DelayBetweenRequestsInMS)
				assert.Equal(t, tt.wantedState.SuccessRate, state.SuccessRate)
				assert.NotNil(t, state.ExecutionID)
				assert.NotNil(t, state.Timeout)
			}
		})
	}
}

func TestNewHTTPCheckActionPeriodically_All_Success(t *testing.T) {
	c, err := kfake.NewCluster(
		kfake.SeedTopics(-1, "steadybit"),
		kfake.NumBrokers(1),
	)
	require.NoError(t, err)
	defer c.Close()

	seeds := c.ListenAddrs()
	seedBrokers := strings.Join(seeds, ",")

	// Initialize cluster configuration for test
	config.SetClustersForTest(map[string]*config.ClusterConfig{
		"test-cluster": {
			SeedBrokers: seedBrokers,
		},
	})

	action := produceMessageActionPeriodically{}
	state := action.NewEmptyState()
	prepareActionRequestBody := extutil.JsonMangle(action_kit_api.PrepareActionRequestBody{
		Target: &action_kit_api.Target{
			Attributes: map[string][]string{
				"kafka.topic.name":   {"steadybit"},
				"kafka.cluster.name": {"test-cluster"},
			},
		},
		Config: map[string]any{
			"recordsPerSecond": 1,
			"maxConcurrent":    2,
			"recordKey":        "steadybit5",
			"recordValue":      "test5",
			"recordHeaders": []any{
				map[string]any{"key": "test", "value": "test"},
			},
			"duration": 10000,
		},
		ExecutionId: uuid.New(),
	})

	// Prepare
	prepareResult, err := action.Prepare(t.Context(), &state, prepareActionRequestBody)
	assert.NoError(t, err)
	assert.Nil(t, prepareResult)
	assert.Greater(t, state.DelayBetweenRequestsInMS, extutil.ToInt64(0))

	executionRunData, err := action.getExecutionRunData(state.ExecutionID)
	assert.NoError(t, err)
	assert.NotNil(t, executionRunData)

	// Start
	startResult, err := action.Start(t.Context(), &state)
	assert.NoError(t, err)
	assert.Nil(t, startResult)

	// Status
	statusResult, err := action.Status(t.Context(), &state)
	assert.NoError(t, err)
	assert.NotNil(t, statusResult.Metrics)

	time.Sleep(10 * time.Second)

	// Status completed
	statusResult, err = action.Status(t.Context(), &state)
	assert.NoError(t, err)
	assert.Equal(t, false, statusResult.Completed)

	// Stop
	stopResult, err := action.Stop(t.Context(), &state)
	assert.NoError(t, err)
	assert.NotNil(t, stopResult.Metrics)
	assert.Nil(t, stopResult.Error)
	assert.Greater(t, executionRunData.requestSuccessCounter.Load(), uint64(9))
}

func TestNewHTTPCheckActionPeriodically_All_Failure(t *testing.T) {
	c, err := kfake.NewCluster(
		kfake.SeedTopics(-1, "steadybit"),
		kfake.NumBrokers(1),
	)
	require.NoError(t, err)
	defer c.Close()

	seeds := c.ListenAddrs()
	seedBrokers := strings.Join(seeds, ",")

	// Initialize cluster configuration for test
	config.SetClustersForTest(map[string]*config.ClusterConfig{
		"test-cluster": {
			SeedBrokers: seedBrokers,
		},
	})

	action := produceMessageActionPeriodically{}
	state := action.NewEmptyState()
	prepareActionRequestBody := extutil.JsonMangle(action_kit_api.PrepareActionRequestBody{
		Target: &action_kit_api.Target{
			Attributes: map[string][]string{
				"kafka.topic.name":   {"invalid"},
				"kafka.cluster.name": {"test-cluster"},
			},
		},
		Config: map[string]any{
			"recordsPerSecond": 1,
			"maxConcurrent":    1,
			"recordKey":        "steadybit5",
			"recordValue":      "test5",
			"recordHeaders": []any{
				map[string]any{"key": "test", "value": "test"},
			},
			"recordAttributes": "243",
			"duration":         10000,
			"successRate":      100,
		},
		ExecutionId: uuid.New(),
	})

	// Prepare
	prepareResult, err := action.Prepare(t.Context(), &state, prepareActionRequestBody)
	assert.NoError(t, err)
	assert.Nil(t, prepareResult)
	assert.Greater(t, state.DelayBetweenRequestsInMS, extutil.ToInt64(0))

	// Start
	startResult, err := action.Start(t.Context(), &state)
	assert.NoError(t, err)
	assert.Nil(t, startResult)

	// Status
	statusResult, err := action.Status(t.Context(), &state)
	assert.NoError(t, err)
	assert.NotNil(t, statusResult.Metrics)

	time.Sleep(5 * time.Second)

	// Status completed
	statusResult, err = action.Status(t.Context(), &state)
	assert.NoError(t, err)
	assert.Equal(t, statusResult.Completed, false)

	executionRunData, err := action.getExecutionRunData(state.ExecutionID)
	assert.NoError(t, err)
	assert.Greater(t, executionRunData.requestCounter.Load(), uint64(0))

	// Stop
	stopResult, err := action.Stop(t.Context(), &state)
	assert.NoError(t, err)
	assert.NotNil(t, stopResult.Metrics)
	assert.NotNil(t, stopResult.Error)
	assert.Equal(t, stopResult.Error.Title, "Success rate (0.00%) was below 100%")
	assert.Equal(t, executionRunData.requestSuccessCounter.Load(), uint64(0))
}
