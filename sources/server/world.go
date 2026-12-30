package main

import (
	"gopkg.in/yaml.v3"
	"os"
)

type WorldFile struct {
	// If "world" in YAML file, its value goes in my "World" variable
	World World `yaml:"world"`
}

type World struct {
	StartRoom string               `yaml:"start_room"`
	Locations map[string]*Location `yaml:"locations"`
	Items     map[string]*Item     `yaml:"items"`
	NPCS      map[string]*NPC      `yaml:"npcs"`
	Quests    map[string]*Quest    `yaml:"quests"`
}

type Location struct {
	ID          string            `yaml:"-"`
	Name        string            `yaml:"name"`
	Description string            `yaml:"description"`
	Safe        bool              `yaml:"safe"`
	Exits       map[string]string `yaml:"exits"`
	Items       []string          `yaml:"items"`
	Spawns      []*Spawn          `yaml:"spawns"`
	Players     []string          `yaml:"-"` // ignored when deserializing: not in yaml that represent initial state world. Players will be added when authentified (that can never append)
}

type Spawn struct {
	NPCType string `yaml:"npc_type"`
	Count   int    `yaml:"count"`
}

type Item struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Obtainable  bool   `yaml:"obtainable"`
}

type NPC struct {
	Name        string         `yaml:"name"`
	Role        string         `yaml:"role"`
	Description string         `yaml:"description"`
	Dialogue    []string       `yaml:"dialogue"`
	Quests      []string       `yaml:"quests"`
	Stats       map[string]int `yaml:"stats"`
}

type Quest struct {
	Title         string         `yaml:"title"`
	Giver         string         `yaml:"giver"`
	Type          string         `yaml:"type"`
	Description   string         `yaml:"description"`
	TargetItem    string         `yaml:"target_item"`
	TargetNPC     string         `yaml:"target_npc"`
	RequiredCount int            `yaml:"required_count"`
	Reward        map[string]int `yaml:"reward"`
}

func LoadWorld(path string) (*World, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var wf WorldFile

	// deserializing yaml data into wf
	err = yaml.Unmarshal(data, &wf)
	if err != nil {
		return nil, err
	}

	// fill each *Location.id with its corresponding parent ID
	// Ex: world.Locations["loc.square"].id = "loc.square"
	for id, loc := range wf.World.Locations {
		if loc == nil {
			continue
		}

		loc.ID = id

		// Initialize players and items for each location
		if loc.Players == nil {
			loc.Players = []string{}
		}
		if loc.Items == nil {
			loc.Items = []string{}
		}
	}

	return &wf.World, nil
}
