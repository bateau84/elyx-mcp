package main

import (
	"context"
	"encoding/json"
	"slices"
)

// Tree expansion can succeed with unresolved bindings. Elyx reports the
// problem on the declaring file, which may be several imports from a board.
type resolutionIssue struct {
	Path string `json:"path,omitempty"`
	Code string `json:"code"`
}

type editorReport struct {
	Diagnostics []struct {
		File     string `json:"filePath"`
		Findings []struct {
			Code string `json:"code"`
		} `json:"diagnostics"`
	} `json:"diagnostics"`
	Summary struct {
		Total *int `json:"total"`
	} `json:"summary"`
}

func (p project) resolutionIssues(ctx context.Context, board string, files []string) ([]resolutionIssue, error) {
	unavailable := []resolutionIssue{{Code: "diagnostics-unavailable"}}
	if len(files) == 0 {
		return []resolutionIssue{}, nil
	}
	args := []string{"diagnostics", "--editor-only", "--"}
	raw, err := p.run(ctx, append(args, files...)...)
	var report editorReport
	if err != nil && ctx.Err() != nil {
		return unavailable, err
	}
	if err != nil || json.Unmarshal(raw, &report) != nil || report.Summary.Total == nil || report.Diagnostics == nil {
		return unavailable, nil
	}
	issues := []resolutionIssue{}
	var affected []string
	count := 0
	for _, group := range report.Diagnostics {
		path := p.relative(group.File)
		if !slices.Contains(files, path) {
			return unavailable, nil
		}
		affected = append(affected, path)
		for _, finding := range group.Findings {
			count++
			if finding.Code == "" {
				return unavailable, nil
			}
			if len(issues) < 20 {
				issues = append(issues, resolutionIssue{Path: path, Code: finding.Code})
			}
		}
	}
	if count != *report.Summary.Total {
		return unavailable, nil
	}
	if count > len(issues) {
		issues = append(issues, resolutionIssue{Code: "more-diagnostics"})
	}
	if board != "" && len(issues) > 0 && !slices.Contains(affected, board) {
		unrelated, err := p.unrelated(ctx, board, affected)
		if err != nil && ctx.Err() != nil {
			return issues, err
		}
		if unrelated {
			return []resolutionIssue{}, nil
		}
	}
	return issues, nil
}

// Only exclude findings when the project indexes the whole root and Elyx
// confirms the board imports none of the affected files. Batch the check.
func (p project) unrelated(ctx context.Context, board string, affected []string) (bool, error) {
	config, err := p.json(ctx, "project-config", ".")
	if err != nil {
		return false, err
	}
	if config["projectRoot"] != p.root {
		return false, nil
	}
	effective, _ := config["effectiveConfig"].(object)
	files, _ := effective["files"].(object)
	include, _ := files["include"].([]any)
	exclude, ok := files["exclude"].([]any)
	if len(include) != 1 || include[0] != "." || !ok || len(exclude) != 0 {
		return false, nil
	}
	args := []string{"diagnostics", "--editor-only", "--importers", "--"}
	raw, err := p.run(ctx, append(args, affected...)...)
	var result struct {
		Importers []string `json:"importers"`
	}
	if err != nil {
		return false, err
	}
	if json.Unmarshal(raw, &result) != nil || result.Importers == nil {
		return false, nil
	}
	for _, file := range result.Importers {
		if file == "" || p.relative(file) == board {
			return false, nil
		}
	}
	return true, nil
}
