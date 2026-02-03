package task

type TaskQuery struct {
	Page      int
	Limit     int
	Completed *bool
	Search    string
}
