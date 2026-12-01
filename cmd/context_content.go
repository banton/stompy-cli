package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"io"
	"os"
	"strings"
)

// resolveContent reads content from --content flag, @file reference, or stdin.
func resolveContent(cmd *cobra.Command) (string, error) {
	contentFlag, _ := cmd.Flags().GetString("content")

	// Check if stdin has data (pipe)
	if contentFlag == "" {
		stat, _ := os.Stdin.Stat()
		if (stat.Mode() & os.ModeCharDevice) == 0 {
			data, err := io.ReadAll(os.Stdin)
			if err != nil {
				return "", fmt.Errorf("reading stdin: %w", err)
			}
			return string(data), nil
		}
		return "", fmt.Errorf("--content flag is required (or pipe content via stdin)")
	}

	// @file reference
	if strings.HasPrefix(contentFlag, "@") {
		filePath := strings.TrimPrefix(contentFlag, "@")
		data, err := os.ReadFile(filePath)
		if err != nil {
			return "", fmt.Errorf("reading file %q: %w", filePath, err)
		}
		return string(data), nil
	}

	return contentFlag, nil
}
