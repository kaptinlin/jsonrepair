package jsonrepair

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRepairPreservesEscapedPathBackslashes(t *testing.T) {
	t.Parallel()

	paths := []struct {
		name string
		path string
	}{
		{"drive", `C:\Users\Alice\Documents\Reports\annual-budget.xlsx`},
		{"unc", `\\fileserver\Department\MonthlyReports\budget.xlsx`},
		{"relative", `project-directory\source-files\components\application.go`},
		{"root relative", `\Users\Alice\Documents\Reports\annual-budget.xlsx`},
		{"unicode", `C:\Users\Alice\Documents\研究资料\年度报告.json`},
		{"quote", `C:\Documents\project-directory\say "hello".txt`},
	}

	for _, path := range paths {
		for _, trailingComma := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/trailing_comma=%t", path.name, trailingComma), func(t *testing.T) {
				t.Parallel()

				// Start with a correctly serialized tool-style argument. Repairing
				// surrounding syntax must not change its path value.
				encoded, err := json.Marshal(map[string]string{"file_path": path.path})
				require.NoError(t, err)
				input := string(encoded)
				if trailingComma {
					input = strings.TrimSuffix(input, "}") + ",}"
				}

				repaired, err := Repair(input)
				require.NoError(t, err)
				var decoded map[string]string
				require.NoError(t, json.Unmarshal([]byte(repaired), &decoded))
				assert.Equal(t, path.path, decoded["file_path"])
			})
		}
	}
}

func TestRepairRawUNCPathBackslashes(t *testing.T) {
	t.Parallel()

	for _, path := range []string{
		`\\fileserver\Department\MonthlyReports\budget.xlsx`,
		`\\network\temporary-directory\file-name.txt`,
	} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			repaired, err := Repair(`{"file_path":"` + path + `"}`)
			require.NoError(t, err)
			var decoded map[string]string
			require.NoError(t, json.Unmarshal([]byte(repaired), &decoded))
			assert.Equal(t, path, decoded["file_path"])
		})
	}
}

func TestRepairPathDetectionStaysInsideString(t *testing.T) {
	t.Parallel()

	repaired, err := Repair(`{"file_path":"\\annual-report.txt","other_path":"C:\Documents\backup-file.txt"}`)
	require.NoError(t, err)
	var decoded map[string]string
	require.NoError(t, json.Unmarshal([]byte(repaired), &decoded))
	assert.Equal(t, `\annual-report.txt`, decoded["file_path"])
	assert.Equal(t, `C:\Documents\backup-file.txt`, decoded["other_path"])
}
