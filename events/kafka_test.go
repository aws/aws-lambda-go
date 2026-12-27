// Copyright 2020 Amazon.com, Inc. or its affiliates. All Rights Reserved.
package events

import (
	"encoding/json"
	"math/rand"
	"strconv"
	"testing"

	"github.com/aws/aws-lambda-go/events/test"
	"github.com/stretchr/testify/assert"
)

func TestKafkaEventMarshaling(t *testing.T) {

	// 1. read JSON from file
	inputJSON := test.ReadJSONFromFile(t, "./testdata/kafka-event.json")

	// 2. de-serialize into Go object
	var inputEvent KafkaEvent
	if err := json.Unmarshal(inputJSON, &inputEvent); err != nil {
		t.Errorf("could not unmarshal event. details: %v", err)
	}

	// expected values for header
	var headerValues [5]byte
	headerValues[0] = 118
	headerValues[1] = 220 // -36 + 256
	headerValues[2] = 0
	headerValues[3] = 127
	headerValues[4] = 128 // -128 + 256

	assert.Equal(t, inputEvent.BootstrapServers, "b-2.demo-cluster-1.a1bcde.c1.kafka.us-east-1.amazonaws.com:9092,b-1.demo-cluster-1.a1bcde.c1.kafka.us-east-1.amazonaws.com:9092")
	assert.Equal(t, inputEvent.EventSource, "aws:kafka")
	assert.Equal(t, inputEvent.EventSourceARN, "arn:aws:kafka:us-west-2:012345678901:cluster/ExampleMSKCluster/e9f754c6-d29a-4430-a7db-958a19fd2c54-4")
	for _, records := range inputEvent.Records {
		for _, record := range records {
			utc := record.Timestamp.UTC()
			assert.Equal(t, 2020, utc.Year())
			assert.Equal(t, record.Key, "OGQ1NTk2YjQtMTgxMy00MjM4LWIyNGItNmRhZDhlM2QxYzBj")
			assert.Equal(t, record.Value, "OGQ1NTk2YjQtMTgxMy00MjM4LWIyNGItNmRhZDhlM2QxYzBj")

			for _, header := range record.Headers {
				for key, value := range header {
					assert.Equal(t, key, "headerKey")
					for i, headerValue := range value {
						assert.Equal(t, headerValue, headerValues[i])
					}
				}
			}
		}
	}

	// 3. serialize to JSON
	outputJSON, err := json.Marshal(inputEvent)
	if err != nil {
		t.Errorf("could not marshal event. details: %v", err)
	}

	// 4. check result
	assert.JSONEq(t, string(inputJSON), string(outputJSON))
}

func TestKafkaMarshalingMalformedJson(t *testing.T) {
	test.TestMalformedJson(t, &KafkaEvent{})
}

func TestJSONNumberBytesMarshalJSON(t *testing.T) {
	all := make(JSONNumberBytes, 256)
	for i := range all {
		all[i] = byte(i)
	}
	for _, input := range []JSONNumberBytes{nil, {}, {0, 127, 128, 255}, all} {
		signed := make([]int8, len(input))
		for i := range input {
			signed[i] = int8(input[i])
		}
		want, err := json.Marshal(signed)
		assert.NoError(t, err)
		got, err := input.MarshalJSON()
		assert.NoError(t, err)
		assert.Equal(t, string(want), string(got))
	}
}

func BenchmarkKafkaHeader(b *testing.B) {
	for _, size := range []int{0, 1, 16, 128, 1024} {
		header := make(JSONNumberBytes, size)
		rng := rand.New(rand.NewSource(1))
		for i := range header {
			header[i] = byte(rng.Intn(256))
		}
		record := KafkaRecord{Topic: "events", Headers: []map[string]JSONNumberBytes{{"id": header}}}
		b.Run("Bytes/"+strconv.Itoa(size), func(b *testing.B) {
			for b.Loop() {
				if _, err := header.MarshalJSON(); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run("Record/"+strconv.Itoa(size), func(b *testing.B) {
			for b.Loop() {
				if _, err := json.Marshal(&record); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
