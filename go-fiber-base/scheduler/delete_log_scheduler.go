package scheduler

import (
	"fmt"

	"github.com/robfig/cron/v3"
)

func deleteLog() {
	// the actual deleting logic
}

func deleteDailyLogScheduler(TIME string) error {
	c := cron.New()

	_, err := c.AddFunc(TIME, deleteLog)
	if err != nil {
		fmt.Print(err)
		return err
	}

	return nil
}
