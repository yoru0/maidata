package ops

type Event struct {
	Message string
	IsError bool
}

type ProgressFunc func(event Event)

func emit(progress ProgressFunc, message string) {
	if progress != nil {
		progress(Event{Message: message})
	}
}
