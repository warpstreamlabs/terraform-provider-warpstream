package resources

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/warpstreamlabs/terraform-provider-warpstream/internal/provider/utils"
)

func TestConfigurationYAMLChanged(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		plan  string
		state string
		want  bool
	}{
		{
			name:  "identical",
			plan:  "a: 1\nb: 2\n",
			state: "a: 1\nb: 2\n",
			want:  false,
		},
		{
			name:  "formatting only",
			plan:  "a: 1\nb: 2\n",
			state: "a: 1\nb:    2\n",
			want:  false,
		},
		{
			name:  "key order only",
			plan:  "a: 1\nb: 2\n",
			state: "b: 2\na: 1\n",
			want:  false,
		},
		{
			name:  "value changed",
			plan:  "a: 1\nb: 3\n",
			state: "a: 1\nb: 2\n",
			want:  true,
		},
		{
			name:  "key added",
			plan:  "a: 1\nb: 2\nc: 3\n",
			state: "a: 1\nb: 2\n",
			want:  true,
		},
		{
			name:  "invalid plan yaml counts as changed",
			plan:  "a: [1,\n",
			state: "a: 1\n",
			want:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := configurationYAMLChanged(utils.StringToYaml(tt.plan), utils.StringToYaml(tt.state))
			require.Equal(t, tt.want, got)
		})
	}
}
