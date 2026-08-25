package store

import "fmt"

type SectionSnapshot struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Zone   string `json:"zone"`
	WardID string `json:"ward_id"`
}

type PipeStore struct {
	Files    *FileStore
	sections map[string]SectionSnapshot
}

func NewPipeStore(files *FileStore) (*PipeStore, error) {
	pipeStore := &PipeStore{
		Files:    files,
		sections: map[string]SectionSnapshot{},
	}
	var payload map[string]SectionSnapshot
	if err := files.ReadJSON("sections.json", &payload); err != nil {
		return nil, err
	}
	for sectionID, snapshot := range payload {
		pipeStore.sections[sectionID] = snapshot
	}
	return pipeStore, nil
}

func (p *PipeStore) Save(section SectionSnapshot) error {
	p.sections[section.ID] = section
	return p.Files.WriteJSON("sections.json", p.sections)
}

func (p *PipeStore) Load(id string) (SectionSnapshot, error) {
	section, ok := p.sections[id]
	if !ok {
		return SectionSnapshot{}, fmt.Errorf("section %s not found", id)
	}
	return section, nil
}

func (p *PipeStore) All() []SectionSnapshot {
	out := make([]SectionSnapshot, 0, len(p.sections))
	for _, section := range p.sections {
		out = append(out, section)
	}
	return out
}
