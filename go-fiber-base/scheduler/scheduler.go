package scheduler

const DELETED_LOG_TIME string = "59 23 * * *"

func StartScheduler() {
	// delete log file at given time
	err := deleteDailyLogScheduler(DELETED_LOG_TIME)
	if err != nil {
		panic(err)
	}
}
