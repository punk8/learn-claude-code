package core

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Skill struct {
	Name        string
	Description string
	Tags        string
	Body        string
	Path        string
}

type SkillLoader struct {
	Skills map[string]Skill
}

func NewSkillLoader(skillsDir string) (*SkillLoader, error) {
	loader := &SkillLoader{
		Skills: map[string]Skill{},
	}
	info, err := os.Stat(skillsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return loader, nil
		}
		return nil, err
	}
	if !info.IsDir() {
		return loader, nil
	}

	err = filepath.WalkDir(skillsDir, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || d.Name() != "SKILL.md" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		meta, body := parseFrontmatter(string(data))
		name := strings.TrimSpace(meta["name"])
		if name == "" {
			name = filepath.Base(filepath.Dir(path))
		}
		loader.Skills[name] = Skill{
			Name:        name,
			Description: strings.TrimSpace(meta["description"]),
			Tags:        strings.TrimSpace(meta["tags"]),
			Body:        strings.TrimSpace(body),
			Path:        path,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return loader, nil
}

func parseFrontmatter(text string) (map[string]string, string) {
	meta := map[string]string{}
	if !strings.HasPrefix(text, "---\n") {
		return meta, text
	}
	rest := strings.TrimPrefix(text, "---\n")
	idx := strings.Index(rest, "\n---\n")
	if idx < 0 {
		return meta, text
	}
	fm := rest[:idx]
	body := rest[idx+5:]
	for _, line := range strings.Split(fm, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		meta[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), `"'`)
	}
	return meta, body
}

func (s *SkillLoader) Descriptions() string {
	if s == nil || len(s.Skills) == 0 {
		return "(no skills available)"
	}
	names := make([]string, 0, len(s.Skills))
	for name := range s.Skills {
		names = append(names, name)
	}
	sort.Strings(names)

	lines := make([]string, 0, len(names))
	for _, name := range names {
		skill := s.Skills[name]
		desc := skill.Description
		if desc == "" {
			desc = "No description"
		}
		line := fmt.Sprintf("  - %s: %s", name, desc)
		if skill.Tags != "" {
			line += fmt.Sprintf(" [%s]", skill.Tags)
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func (s *SkillLoader) Content(name string) string {
	if s == nil {
		return "Error: Skill loader is not initialized"
	}
	skill, ok := s.Skills[name]
	if !ok {
		names := make([]string, 0, len(s.Skills))
		for n := range s.Skills {
			names = append(names, n)
		}
		sort.Strings(names)
		return fmt.Sprintf("Error: Unknown skill %q. Available: %s", name, strings.Join(names, ", "))
	}
	return fmt.Sprintf("<skill name=\"%s\">\n%s\n</skill>", name, skill.Body)
}
