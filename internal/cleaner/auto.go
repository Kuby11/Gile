package cleaner

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"gile/internal/config"
	"gile/internal/disk"
	"gile/internal/platform/current"
)

type Report struct {
	Deleted  Result   // from caches, for good
	Recycled Result   // by rules, to the trash
	Problems []string // rules that could not run
}

func (r Report) String() string {
	parts := []string{fmt.Sprintf(
		"Deleted %s of caches, moved %s to the %s",
		disk.FormatSize(r.Deleted.Bytes),
		disk.FormatSize(r.Recycled.Bytes),
		current.System().Info().Trash,
	)}

	failed := r.Deleted.Failed + r.Recycled.Failed
	if failed > 0 {
		parts = append(parts, fmt.Sprintf("%d files could not be removed", failed))
	}

	parts = append(parts, r.Problems...)

	return strings.Join(parts, "; ")
}

// Run clears the chosen caches and applies the rules. toTrash moves a file to
// the trash.
//
// The rules come last, so that a chosen trash is emptied of what the user
// deleted before, and what the rules put in it can still be restored.
func Run(settings config.AutoClean, toTrash func(path string) error) Report {
	var report Report

	for _, cache := range Caches() {
		if slices.Contains(settings.Caches, cache.Name) {
			report.Deleted.add(cache.Clean())
		}
	}

	for _, rule := range settings.Rules {
		result, err := applyRule(rule, toTrash)
		if err != nil {
			report.Problems = append(report.Problems, fmt.Sprintf("%s: %v", rule.Folder, err))
		}

		report.Recycled.add(result)
	}

	return report
}

func applyRule(rule config.Rule, toTrash func(path string) error) (Result, error) {
	if err := CheckRule(rule); err != nil {
		return Result{}, err
	}

	tree, err := disk.Scan(context.Background(), rule.Folder, new(disk.Progress))
	if err != nil {
		return Result{}, err
	}

	var result Result

	for _, file := range disk.MarkUnused(tree, DaysAgo(rule.Days), 0) {
		if err := toTrash(file.Path()); err != nil {
			result.Failed++

			continue
		}

		result.Files++
		result.Bytes += file.Size()
	}

	return result, nil
}

func CheckRule(rule config.Rule) error {
	if !filepath.IsAbs(rule.Folder) {
		return errors.New("choose a folder")
	}

	if rule.Days < 1 {
		return errors.New("files must be unused for at least a day")
	}

	if disk.InProgramFolder(rule.Folder) {
		return errors.New("programs need the files in this folder")
	}

	return disk.CheckDelete(rule.Folder)
}

func DaysAgo(days int) time.Time {
	return time.Now().AddDate(0, 0, -days)
}
