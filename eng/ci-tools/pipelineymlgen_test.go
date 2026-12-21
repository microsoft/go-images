package ci_tools

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestPipelineGenReproducible(t *testing.T) {
	cmd := exec.Command("go", "run", "github.com/microsoft/go-infra/cmd/pipelineymlgen", "-exit-code", "-r", "../pipeline")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("pipelineymlgen reproduciblility check failed: %v\nOutput:\n%s\nRun 'go generate ./cmd/pipelineymlgen' if differences are expected.", err, out)
	}
}

func TestRollingPublicationPreview(t *testing.T) {
	if os.Getenv("GO_IMAGES_PREVIEW") != "1" {
		t.Skip("set GO_IMAGES_PREVIEW=1 to run the authenticated Azure DevOps preview")
	}
	previewRef := os.Getenv("GO_IMAGES_PREVIEW_REF")
	if previewRef == "" {
		t.Fatal("set GO_IMAGES_PREVIEW_REF to an Azure Repos ref containing the pipeline changes")
	}
	for _, test := range []struct {
		name       string
		unofficial bool
		params     map[string]string
		wantYAML   []string
		wantError  string
	}{
		{
			name:   "current build",
			params: map[string]string{"sourceBuildPipelineRunId": "0"},
			wantYAML: []string{
				"IMAGEBUILDER_PUBLISH_REPO_PREFIX: public/",
				"IMAGEBUILDER_BUILD_REPO_PREFIX: build-staging/$(Build.BuildId)/",
			},
		},
		{
			name:   "retry publish",
			params: map[string]string{"publishRepoPrefix": "public/", "sourceBuildPipelineRunId": "2147483647"},
			wantYAML: []string{
				"IMAGEBUILDER_PUBLISH_REPO_PREFIX: public/",
				"IMAGEBUILDER_BUILD_REPO_PREFIX: build-staging/2147483647/",
			},
		},
		{name: "dry run", params: map[string]string{"publishRepoPrefix": "dev/"}, wantYAML: []string{"IMAGEBUILDER_PUBLISH_REPO_PREFIX: dev/"}},
		{name: "official rejects private prefix", params: map[string]string{"publishRepoPrefix": "private/internal/"}, wantError: "publishRepoPrefix"},
		{name: "unknown prefix", params: map[string]string{"publishRepoPrefix": "other/"}, wantError: "publishRepoPrefix"},
		{name: "prefix with whitespace", params: map[string]string{"publishRepoPrefix": "dev/ "}, wantError: "publishRepoPrefix"},
		{name: "quoted prefix", params: map[string]string{"publishRepoPrefix": `"dev/"`}, wantError: "publishRepoPrefix"},
		{name: "multiline prefix", params: map[string]string{"publishRepoPrefix": "dev/\nother/"}, wantError: "publishRepoPrefix"},
		{name: "command separator prefix", params: map[string]string{"publishRepoPrefix": "dev/; echo injected"}, wantError: "publishRepoPrefix"},
		{name: "empty build ID", params: map[string]string{"sourceBuildPipelineRunId": ""}, wantError: "sourceBuildPipelineRunId"},
		{name: "negative build ID", params: map[string]string{"sourceBuildPipelineRunId": "-1"}, wantError: "sourceBuildPipelineRunId must be"},
		{name: "fractional build ID", params: map[string]string{"sourceBuildPipelineRunId": "12.5"}, wantError: "sourceBuildPipelineRunId must be"},
		{name: "fraction rounds to zero", params: map[string]string{"sourceBuildPipelineRunId": "0.000000000001"}, wantError: "sourceBuildPipelineRunId must be"},
		{name: "text build ID", params: map[string]string{"sourceBuildPipelineRunId": "not-a-build-id"}, wantError: "not a valid Number"},
		{name: "multiline build ID", params: map[string]string{"sourceBuildPipelineRunId": "12\n34"}, wantError: "not a valid Number"},
		{name: "quoted build ID", params: map[string]string{"sourceBuildPipelineRunId": `"123"`}, wantError: "not a valid Number"},
		{name: "out of range build ID", params: map[string]string{"sourceBuildPipelineRunId": "2147483648"}, wantError: "sourceBuildPipelineRunId must be"},
		{
			name:       "unofficial dev default",
			unofficial: true,
			wantYAML: []string{
				"IMAGEBUILDER_PUBLISH_REPO_PREFIX: dev/",
				"IMAGEBUILDER_BUILD_REPO_PREFIX: build-staging/$(Build.BuildId)/",
			},
		},
		{
			name:       "unofficial rejects public prefix",
			unofficial: true,
			params:     map[string]string{"publishRepoPrefix": "public/"},
			wantError:  "publishRepoPrefix",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			pipelineID := "1023"
			if test.unofficial {
				pipelineID = "1492"
			}
			params := test.params
			if params == nil {
				params = map[string]string{}
			}
			// Load the pipeline YAML and its templates from the same ref.
			body, err := json.Marshal(map[string]any{
				"previewRun":         true,
				"templateParameters": params,
				"resources": map[string]any{
					"repositories": map[string]any{
						"self": map[string]string{"refName": previewRef},
					},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(t.Context(), "az", "rest", "--method", "post",
				"--uri", "https://dev.azure.com/dnceng/internal/_apis/pipelines/"+pipelineID+"/preview?api-version=7.1",
				"--resource", "499b84ac-1321-427f-aa17-267ca6975798", "--body", string(body),
				"--only-show-errors", "--query", "finalYaml", "-o", "tsv")
			out, err := cmd.CombinedOutput()
			if test.wantError != "" {
				if err == nil || !strings.Contains(string(out), test.wantError) {
					t.Fatalf("expected preview to reject %s, got %v: %.1000s", test.wantError, err, out)
				}
				return
			}
			if err != nil {
				t.Fatalf("preview failed: %v: %.1000s", err, out)
			}
			for _, want := range test.wantYAML {
				if !strings.Contains(string(out), want) {
					t.Errorf("compiled YAML is missing %q", want)
				}
			}
		})
	}
}
