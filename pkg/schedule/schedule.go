package schedule

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/config"
	"github.com/aziontech/azion-cli/pkg/logger"
	"go.uber.org/zap"
)

type Factory struct {
	Schedule      Schedule
	Dir           func() config.DirPath
	Join          func(elem ...string) string
	Stat          func(name string) (os.FileInfo, error)
	IsNotExist    func(err error) bool
	Marshal       func(v any) ([]byte, error)
	WriteFile     func(name string, data []byte, perm os.FileMode) error
	ReadFile      func(name string) ([]byte, error)
	Unmarshal     func(data []byte, v any) error
	MarshalIndent func(v any, prefix, indent string) ([]byte, error)
}

var factoryShedule Factory

func init() {
	InjectFactory(nil)
}

func InjectFactory(fact *Factory) *Factory {
	if fact != nil {
		factoryShedule = *fact
		return fact
	}

	f := &Factory{
		Dir:           config.Dir,
		Join:          filepath.Join,
		Stat:          os.Stat,
		IsNotExist:    os.IsNotExist,
		Marshal:       json.Marshal,
		WriteFile:     os.WriteFile,
		ReadFile:      os.ReadFile,
		Unmarshal:     json.Unmarshal,
		MarshalIndent: json.MarshalIndent,
	}
	factoryShedule = *f
	return f
}

type Schedule struct {
	Name string    `json:"name"`
	Time time.Time `json:"time"` // schedule creation time
	Kind string    `json:"kind"`
	// Target binds a job to the storage endpoint and credential that
	// scheduled it, as a hash. A later command may run with another token or
	// endpoint (--token, AZIONCLI_TOKEN, AZIONCLI_STORAGE_URL), and the retry
	// must not reach a same-named bucket there.
	Target string `json:"target,omitempty"`
	// Attempted is when the job last ran and failed. A due job that fails
	// waits another 24 hours from then: ExecSchedules runs before every
	// command, and retrying at each one sent every refused deletion again,
	// one request after another, before the command itself could start.
	Attempted time.Time `json:"attempted,omitzero"`
}

// due says whether a job may run now: 24 hours after it was scheduled, and
// 24 hours after its last failed attempt, if any.
func (s Schedule) due() bool {
	if !CheckIf24HoursPassed(s.Time) {
		return false
	}
	return s.Attempted.IsZero() || CheckIf24HoursPassed(s.Attempted)
}

func NewSchedule(fact *Factory, cmdFactory *cmdutil.Factory, name string, kind string) error {
	factory := InjectFactory(fact)
	factory.Schedule.Name = name
	factory.Schedule.Time = time.Now()
	factory.Schedule.Kind = kind
	factory.Schedule.Target = ""
	factory.Schedule.Attempted = time.Time{}
	if target := targets[kind]; target != nil && cmdFactory != nil {
		factory.Schedule.Target = target(cmdFactory)
	}

	var activeProfile string
	if cmdFactory != nil {
		activeProfile = cmdFactory.GetActiveProfile()
	}

	schedules, err := factory.readFileScheduleForProfile(activeProfile)
	if err != nil {
		logger.Debug("Error while reading the schedule", zap.Error(err))
		return err
	}

	// Scheduling the same deletion again replaces the job, so it runs once,
	// 24 hours after the latest request, rather than once per request.
	kept := schedules[:0]
	for _, s := range schedules {
		if s.Kind == factory.Schedule.Kind && s.Name == factory.Schedule.Name && s.Target == factory.Schedule.Target {
			continue
		}
		kept = append(kept, s)
	}
	schedules = append(kept, factory.Schedule)

	err = factory.createFileScheduleForProfile(schedules, activeProfile)
	if err != nil {
		logger.Debug("Scheduling error", zap.Error(err))
		return err
	}
	return nil
}

func (s *Factory) createFileScheduleForProfile(schedules []Schedule, profile string) error {
	b, err := s.MarshalIndent(schedules, "  ", " ")
	if err != nil {
		return err
	}
	configPath := s.Dir()
	if profile != "" {
		configPath.Dir = filepath.Join(configPath.Dir, profile)
	}
	path := s.Join(configPath.Dir, configPath.Schedule)
	return s.WriteFile(path, b, 0666)
}

func (s *Factory) readFileScheduleForProfile(profile string) ([]Schedule, error) {
	configPath := config.Dir()
	if profile != "" {
		configPath.Dir = filepath.Join(configPath.Dir, profile)
	}
	schedules := []Schedule{}

	path := s.Join(configPath.Dir, configPath.Schedule)

	// Checks if the file exists in the given path
	if _, err := s.Stat(path); s.IsNotExist(err) {
		data, err := s.Marshal(&schedules)
		if err != nil {
			return nil, err
		}

		if err := s.WriteFile(path, data, 0666); err != nil {
			return nil, err
		}
		return schedules, nil
	}

	file, err := s.ReadFile(path)
	if err != nil {
		return nil, err
	}

	err = s.Unmarshal(file, &schedules)
	if err != nil {
		return nil, err
	}
	return schedules, nil
}

func ExecSchedules(factory *cmdutil.Factory) {
	logger.Debug("Exec Schedules")
	activeProfile := factory.GetActiveProfile()
	schedules, err := factoryShedule.readFileScheduleForProfile(activeProfile)
	if err != nil {
		logger.Debug("Error while reading the schedule", zap.Error(err))
		return
	}

	scheds := []Schedule{}
	for _, s := range schedules {
		var here string
		if target := targets[s.Kind]; target != nil {
			here = target(factory)
		}

		// A schedule that is not due yet is kept for a later run. Dropping it
		// here, as this loop once did, lost every deletion scheduled less than
		// 24 hours before the next command, which is every one of them.
		if !s.due() {
			scheds = append(scheds, s)
			continue
		}
		if targets[s.Kind] != nil {
			switch s.Target {
			case "":
				// Nothing records the account and endpoint that scheduled it
				// (released CLIs wrote legacy entries this way), so it is
				// never run. Guessing one, such as the account of the first
				// run that sees it, could delete a same-named bucket where
				// nothing was scheduled. The base CLI dropped such entries
				// on the next command anyway.
				logger.Debug("Dropping a schedule without a target", zap.String("name", s.Name))
				continue
			case here:
			default:
				// Scheduled against another endpoint or credential: kept for
				// a run that has those again, never sent here.
				logger.Debug("Skipping a schedule for another target", zap.String("name", s.Name))
				scheds = append(scheds, s)
				continue
			}
		}
		trigger := triggers[s.Kind]
		if trigger == nil {
			logger.Debug("Unknown schedule kind, dropping it", zap.String("kind", s.Kind))
			continue
		}
		if err := trigger(factory, s.Name); err != nil {
			logger.Debug("Event execution error", zap.Error(err))
			s.Attempted = time.Now()
			scheds = append(scheds, s)
		}
	}

	if err := factoryShedule.createFileScheduleForProfile(scheds, activeProfile); err != nil {
		logger.Debug("Scheduling error", zap.Error(err))
	}
}

// CheckIf24HoursPassed Checks if the current time is before 24 hours after the time 's'.
func CheckIf24HoursPassed(passed time.Time) bool {
	now := time.Now()
	diff := now.Sub(passed)
	return diff >= 24*time.Hour
}
