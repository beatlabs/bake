package env

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReplacement_SubstrRule(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		envName string
		input   string
		source  string
		target  string
		output  string
	}{
		"url": {
			envName: "TEST_HTTP_URL",
			input:   testMockserverURL,
			source:  "000-mockserver:1080",
			target:  testLocalhostMongo,
			output:  "http://localhost:64952",
		},
		"address": {
			envName: "TEST_KAFKA_BROKER",
			input:   testKafkaAddr,
			source:  testKafkaAddr,
			target:  testLocalhostMongo,
			output:  testLocalhostMongo,
		},
		"other address": {
			envName: "TEST_MONGO",
			input:   testKafkaAddr,
			source:  testMongoAddr,
			target:  testLocalhostMongo,
			output:  testKafkaAddr,
		},
		"other new": {
			envName: "TEST_VALUE",
			input:   "the_queue_name",
			source:  testMongoAddr,
			target:  testLocalhostMongo,
			output:  "the_queue_name",
		},
		"empty": {
			envName: "TEST_EMPTY",
			input:   "",
			source:  testMongoAddr,
			target:  testLocalhostMongo,
			output:  "",
		},
	}

	for name, tt := range testCases {
		tt := tt
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			rule := NewSubstrReplacement(tt.source, tt.target)
			var res string
			if rule.Supports(tt.envName, tt.input) {
				res = rule.Replace(tt.input)
			} else {
				res = tt.output
			}
			assert.Equal(t, tt.output, res)
		})
	}
}

func TestReplacement_MongoUriRule(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		envName string
		input   string
		source  string
		target  string
		output  string
	}{
		"simple string": {
			envName: "TEST_DATA",
			input:   testMongoAddr,
			source:  testMongoAddr,
			target:  testLocalhostMongo,
			output:  testLocalhostMongo,
		},
		"simple mongo uri": { //nolint:gosec // test data
			envName: "TEST_URI",
			input:   "mongodb://root:password@000-mongo:27017", //nolint:gosec // test data
			source:  testMongoAddr,
			target:  testLocalhostMongo,
			output:  testMongoDirectURI,
		},
		"simple mongo uri with ending /": { //nolint:gosec // test data
			envName: "TEST_URI",
			input:   "mongodb://root:password@000-mongo:27017/", //nolint:gosec // test data
			source:  testMongoAddr,
			target:  testLocalhostMongo,
			output:  testMongoDirectURI,
		},
		"mongo uri with query params": { //nolint:gosec // test data
			envName: testMongoURIEnvName,
			input:   "mongodb://root:password@000-mongo:27017?retryWrites=true&w=majority", //nolint:gosec // test data
			source:  testMongoAddr,
			target:  testLocalhostMongo,
			output:  "mongodb://root:password@localhost:64952/?connect=direct&retryWrites=true&w=majority", //nolint:gosec // test data
		},
		"mongo uri with connect param": { //nolint:gosec // test data
			envName: testMongoURIEnvName,
			input:   "mongodb://root:password@000-mongo:27017?connect=direct", //nolint:gosec // test data
			source:  testMongoAddr,
			target:  testLocalhostMongo,
			output:  testMongoDirectURI,
		},
		"mongo uri with query params with ending /": { //nolint:gosec // test data
			envName: testMongoURIEnvName,
			input:   "mongodb://root:password@000-mongo:27017/?retryWrites=true&w=majority", //nolint:gosec // test data
			source:  testMongoAddr,
			target:  testLocalhostMongo,
			output:  "mongodb://root:password@localhost:64952/?connect=direct&retryWrites=true&w=majority", //nolint:gosec // test data
		},
		"other url": {
			envName: "TEST_HTTP_URL",
			input:   testMockserverURL,
			source:  testMongoAddr,
			target:  testLocalhostMongo,
			output:  testMockserverURL,
		},
		"other address": {
			envName: "TEST_KAFKA_BROKER",
			input:   testKafkaAddr,
			source:  testMongoAddr,
			target:  testLocalhostMongo,
			output:  testKafkaAddr,
		},
	}

	for name, tt := range testCases {
		tt := tt
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			rule := mongoURIReplacementRule{
				SubstrReplacementRule{old: tt.source, change: tt.target},
			}
			var res string
			if rule.Supports(tt.envName, tt.input) {
				res = rule.Replace(tt.input)
			} else {
				res = tt.output
			}
			assert.Equal(t, tt.output, res)
		})
	}
}

func TestNewReplacementList(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		sessionFile string
		expList     ReplacementRuleList
		expErr      string
	}{
		"ok": {
			sessionFile: "./testdata/ok.json",
			expList: ReplacementRuleList{
				&SubstrReplacementRule{old: testKafkaAddr, change: "localhost:64949"},
				&SubstrReplacementRule{old: "000-localstack:4566", change: "localhost:64950"},
				&SubstrReplacementRule{old: "000-mockserver:1080", change: "localhost:64953"},
				&mongoURIReplacementRule{SubstrReplacementRule{old: testMongoAddr, change: testLocalhostMongo}},
				&FullReplacementRule{envName: "PATRON_HTTP_DEFAULT_PORT", new: "65071"},
				&SubstrReplacementRule{old: "000-zookeeper:2181", change: "localhost:64951"},
			},
		},
		"empty": {
			sessionFile: "./testdata/empty.json",
			expList:     ReplacementRuleList{},
		},
		"missed localhost": {
			sessionFile: "./testdata/no_localhost.json",
			expErr:      `external service address not registered for "kafka"`,
		},
	}

	for name, tt := range testCases {
		tt := tt
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			session := loadTestSessionFromFile(t, tt.sessionFile)
			replacementList, err := newReplacementRulesList(session, testServiceName)
			if tt.expErr != "" {
				assert.Empty(t, replacementList)
				assert.EqualError(t, err, tt.expErr)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expList, replacementList)
			}
		})
	}
}
