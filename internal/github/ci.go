package github

import (
	"context"
	"log/slog"
)

const ciRollupQuery = `query($owner: String!, $repo: String!, $number: Int!) {
  repository(owner: $owner, name: $repo) {
    pullRequest(number: $number) {
      commits(last: 1) {
        nodes { commit { statusCheckRollup { state } } }
      }
    }
  }
}`

type ciRollupResponse struct {
	Data struct {
		Repository struct {
			PullRequest struct {
				Commits struct {
					Nodes []struct {
						Commit struct {
							StatusCheckRollup *struct {
								State string `json:"state"`
							} `json:"statusCheckRollup"`
						} `json:"commit"`
					} `json:"nodes"`
				} `json:"commits"`
			} `json:"pullRequest"`
		} `json:"repository"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

// fetchCIStatus returns the PR head commit's statusCheckRollup state, the same
// value `gh pr checks` and the merge box use.
func (c *Client) fetchCIStatus(ctx context.Context, owner, repo string, number int) CIStatus {
	body := map[string]any{
		"query":     ciRollupQuery,
		"variables": map[string]any{"owner": owner, "repo": repo, "number": number},
	}
	req, err := c.inner.NewRequest("POST", c.graphqlURL, body)
	if err != nil {
		slog.Warn("build CI rollup request failed", "owner", owner, "repo", repo, "number", number, "err", err)
		return CIUnknown
	}
	var resp ciRollupResponse
	if _, err := c.inner.Do(ctx, req, &resp); err != nil {
		slog.Warn("fetch CI rollup failed", "owner", owner, "repo", repo, "number", number, "err", err)
		return CIUnknown
	}
	if len(resp.Errors) > 0 {
		slog.Warn("CI rollup query errors", "owner", owner, "repo", repo, "number", number, "err", resp.Errors[0].Message)
		return CIUnknown
	}
	nodes := resp.Data.Repository.PullRequest.Commits.Nodes
	if len(nodes) == 0 || nodes[0].Commit.StatusCheckRollup == nil {
		return CIUnknown
	}
	return ciStatusFromRollupState(nodes[0].Commit.StatusCheckRollup.State)
}

func ciStatusFromRollupState(state string) CIStatus {
	switch state {
	case "SUCCESS":
		return CIPassing
	case "FAILURE", "ERROR":
		return CIFailing
	case "PENDING", "EXPECTED":
		return CIPending
	default:
		return CIUnknown
	}
}
