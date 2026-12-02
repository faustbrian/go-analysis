package outboxonly

import "testing"

func TestPublisherPackageMatchesMajorVersions(t *testing.T) {
	t.Parallel()

	cases := []struct {
		path       string
		module     string
		subpackage string
		want       bool
	}{
		{"github.com/faustbrian/go-kafka", "github.com/faustbrian/go-kafka", "", true},
		{"github.com/faustbrian/go-kafka/v2", "github.com/faustbrian/go-kafka", "", true},
		{"github.com/faustbrian/go-kafka/v10", "github.com/faustbrian/go-kafka", "", true},
		{"github.com/faustbrian/go-kafka/v1", "github.com/faustbrian/go-kafka", "", false},
		{"github.com/faustbrian/go-kafka/v0", "github.com/faustbrian/go-kafka", "", false},
		{"github.com/faustbrian/go-kafka/v", "github.com/faustbrian/go-kafka", "", false},
		{"github.com/faustbrian/go-kafka/v2b", "github.com/faustbrian/go-kafka", "", false},
		{"github.com/faustbrian/go-kafka/kafkaservice", "github.com/faustbrian/go-kafka", "", false},
		{"github.com/faustbrian/go-kafkaextra", "github.com/faustbrian/go-kafka", "", false},
		{"github.com/faustbrian/go-kafka/adapters/service", "github.com/faustbrian/go-kafka", "", false},
		{"github.com/faustbrian/go-kafka/adapters/service", "github.com/faustbrian/go-kafka/adapters/service", "", true},
		{"github.com/faustbrian/go-kafka/adapters/service/v3", "github.com/faustbrian/go-kafka/adapters/service", "", true},
		{"github.com/faustbrian/go-kafka/v2/kafkaservice", "github.com/faustbrian/go-kafka", "kafkaservice", true},
		{"github.com/faustbrian/go-kafka/kafkaservice/v2", "github.com/faustbrian/go-kafka", "kafkaservice", true},
		{"github.com/faustbrian/go-kafka/kafkaservice/v1", "github.com/faustbrian/go-kafka", "kafkaservice", false},
		{"github.com/faustbrian/go-kafka/other/v2", "github.com/faustbrian/go-kafka", "kafkaservice", false},
		{"github.com/twmb/franz-go/pkg/kgo", "github.com/twmb/franz-go", "pkg/kgo", true},
		{"github.com/twmb/franz-go/v2/pkg/kgo", "github.com/twmb/franz-go", "pkg/kgo", true},
		{"github.com/twmb/franz-go", "github.com/twmb/franz-go", "pkg/kgo", false},
		{"github.com/twmb/franz-go/pkg/kadm", "github.com/twmb/franz-go", "pkg/kgo", false},
	}
	for _, test := range cases {
		if got := publisherPackage(test.path, test.module, test.subpackage); got != test.want {
			t.Errorf("publisherPackage(%q, %q, %q) = %t, want %t",
				test.path, test.module, test.subpackage, got, test.want)
		}
	}
}
