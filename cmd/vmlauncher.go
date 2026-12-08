package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/cvartan/awakener/pkg/logger"
)

type VMLauncher struct {
	MAC  string `json:"mac"`
	VMId string `json:"vmid"`
}

func (l *VMLauncher) Start(ctx context.Context) error {
	log := logger.New(LogLevel, "launcher")

	// check for running vm
	checkCmd := exec.CommandContext(ctx, "qm", "status", l.VMId)
	o, err := checkCmd.Output()
	if err != nil {
		return err
	}

	str := string(o)
	log.Debug(str)

	if !strings.ContainsAny(strings.ToLower(str), "running") {
		log.Info(fmt.Sprintf("vm id %s is already started", l.VMId))
		return nil
	}

	// start if not running

	cmd := exec.CommandContext(ctx, "qm", "start", l.VMId)
	err = cmd.Run()
	if err != nil {
		return err
	}

	log.Info(fmt.Sprintf("vm id %s is started", l.VMId))

	return nil
}

type VMLauncherRepo struct {
	VMLaunchers map[string]*VMLauncher
	Logger      *logger.Logger
}

func NewVMLaunchersFromJson(source string) (*VMLauncherRepo, error) {
	repo := &VMLauncherRepo{
		Logger: logger.New(LogLevel, "launcher"),
	}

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
