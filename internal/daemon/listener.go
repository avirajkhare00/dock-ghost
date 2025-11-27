package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/avirajkhare/dock-ghost/internal/db"
	"github.com/avirajkhare/dock-ghost/internal/docker"
	"github.com/avirajkhare/dock-ghost/internal/model"
	"github.com/docker/docker/api/types/events"
)

type Daemon struct {
	client *docker.Client
	store  *db.Store
}

func NewDaemon(storePath string) (*Daemon, error) {
	cli, err := docker.NewClient()
	if err != nil {
		return nil, err
	}
	store, err := db.NewStore(storePath)
	if err != nil {
		return nil, err
	}
	return &Daemon{client: cli, store: store}, nil
}

func (d *Daemon) Start(ctx context.Context) error {
	log.Println("Starting dock-ghost daemon...")
	msgs, errs := d.client.Events(ctx)

	for {
		select {
		case err := <-errs:
			return err
		case msg := <-msgs:
			if err := d.handleEvent(ctx, msg); err != nil {
				log.Printf("Error handling event: %v", err)
			}
		case <-ctx.Done():
			return nil
		}
	}
}

func (d *Daemon) handleEvent(ctx context.Context, msg events.Message) error {
	if msg.Type != events.ContainerEventType {
		return nil
	}

	switch msg.Action {
	case "die":
		return d.handleContainerDie(ctx, msg)
		// Can add start, etc.
	}
	return nil
}

func (d *Daemon) handleContainerDie(ctx context.Context, msg events.Message) error {
	containerID := msg.Actor.ID
	info, err := d.client.Inspect(ctx, containerID)
	if err != nil {
		return err
	}

	// Create Run record
	run := model.Run{
		ID:            fmt.Sprintf("%s-%d", containerID, time.Now().Unix()),
		ContainerID:   containerID,
		ContainerName: info.Name, // Note: Name usually starts with /
		ExitCode:      info.State.ExitCode,
		StartedAt:     time.Now(), // This is approximate if we didn't catch start. Ideally use info.State.StartedAt
		EndedAt:       time.Now(),
		ExitError:     info.State.Error,
	}

	// Parse StartedAt from info if possible
	if t, err := time.Parse(time.RFC3339Nano, info.State.StartedAt); err == nil {
		run.StartedAt = t
	}

	// Snapshot config
	configBytes, _ := json.Marshal(info.Config)
	run.Config = string(configBytes)

	log.Printf("Container %s died with code %d. Saving run...", info.Name, run.ExitCode)
	return d.store.SaveRun(run)
}
