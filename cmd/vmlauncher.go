package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type VMLauncher struct {
	MAC  string `json:"mac"`
	VMId string `json:"vmid"`
}

func (l *VMLauncher) Start(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, "qm", "start", l.VMId)

	return cmd.Run()
}

type VMLauncherRepo struct {
	VMLaunchers map[string]*VMLauncher
}

func NewVMLaunchersFromJson(source string) (*VMLauncherRepo, error) {
	repo := &VMLauncherRepo{}

	s, err := os.ReadFile(source)
	if err != nil {
		return nil, fmt.Errorf("read VM's file with error: %v", err)
	}

	var launchers []*VMLauncher
	err = json.Unmarshal(s, &launchers)
	if err != nil {
		return nil, fmt.Errorf("parse VM's data with error: %v", err)
	}

	repo.VMLaunchers = make(map[string]*VMLauncher, len(launchers))
	for _, v := range launchers {
		repo.VMLaunchers[strings.ToLower(strings.ReplaceAll(v.MAC, ":", ""))] = v
	}

	return repo, nil
}
