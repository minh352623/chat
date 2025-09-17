package cronjob

import (
	"context"
	"ecom/global"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
)

type ICronjobService interface {
	Start()
	AddCronJob(name string, spec string, callback func())
	RemoveCronJob(name string)
	AddInterval(name string, milliseconds int, callback func())
	DeleteInterval(name string)
	AddAfterFuc(name string, milliseconds int, callback func(ctx context.Context))
	DeleteAfterFuc(name string)
}

type cronjobService struct {
	cronScheduler *cron.Cron
	cronJobs      map[string]cron.EntryID
	intervals     map[string]*time.Ticker
	intervalFuncs map[string]chan bool
	jobs          map[string]*job
	mu            sync.Mutex
}

type job struct {
	cancelFunc context.CancelFunc
	doneOnce   sync.Once
}

func NewCronjobService() ICronjobService {
	return &cronjobService{
		cronScheduler: cron.New(),
		cronJobs:      make(map[string]cron.EntryID),
		intervals:     make(map[string]*time.Ticker),
		intervalFuncs: make(map[string]chan bool),
		jobs:          make(map[string]*job),
	}
}

func (s *cronjobService) Start() {
	s.cronScheduler.Start()
	global.Logger.Info("✅ Cron scheduler started.")
}

func (s *cronjobService) AddCronJob(name string, spec string, callback func()) {
	s.RemoveCronJob(name) // remove if exists

	s.mu.Lock()
	defer s.mu.Unlock()

	entryID, err := s.cronScheduler.AddFunc(spec, callback)
	if err != nil {
		global.Logger.Error("❌ Failed to add cron job", zap.String("name", name), zap.Error(err))
		return
	}

	s.cronJobs[name] = entryID

	global.Logger.Info("✅ Cron job added", zap.String("name", name), zap.String("spec", spec), zap.Int64("entryID", int64(entryID)))
}

func (s *cronjobService) RemoveCronJob(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entryID, ok := s.cronJobs[name]
	if !ok {
		global.Logger.Warn("⚠️ No cron job found with the name", zap.String("name", name))
		return
	}

	s.cronScheduler.Remove(entryID)
	delete(s.cronJobs, name)

	global.Logger.Info("🗑️ Cron job removed", zap.String("name", name), zap.Int64("entryID", int64(entryID)))
}

// Run a repeating interval
func (s *cronjobService) AddInterval(name string, milliseconds int, callback func()) {
	s.DeleteInterval(name)

	s.mu.Lock()
	defer s.mu.Unlock()

	ticker := time.NewTicker(time.Duration(milliseconds) * time.Millisecond)
	stopChan := make(chan bool)

	s.intervals[name] = ticker
	s.intervalFuncs[name] = stopChan

	go func() {
		global.Logger.Info("⚙️ Interval started", zap.String("name", name))
		for {
			select {
			case <-ticker.C:
				callback()
			case <-stopChan:
				global.Logger.Info("🛑 Interval stopped", zap.String("name", name))
				return
			}
		}
	}()
}

func (s *cronjobService) DeleteInterval(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ticker, tickerExists := s.intervals[name]
	stopChan, chanExists := s.intervalFuncs[name]

	if tickerExists {
		ticker.Stop()
		delete(s.intervals, name)
	}

	if chanExists {
		// Use goroutine to avoid blocking if goroutine is gone
		go func() {
			defer func() {
				if r := recover(); r != nil {
					global.Logger.Warn("Recovered from panic in stopChan", zap.Any("reason", r))
				}
			}()
			stopChan <- true
			close(stopChan)
		}()
		delete(s.intervalFuncs, name)
	}

	if tickerExists || chanExists {
		global.Logger.Info("🧹 Interval cleared", zap.String("name", name))
	} else {
		global.Logger.Warn("⚠️ No interval found with the name", zap.String("name", name))
	}
}

// AddAfterFuc implements ICronjobService.
func (s *cronjobService) AddAfterFuc(name string, milliseconds int, callback func(ctx context.Context)) {
	s.DeleteAfterFuc(name)

	s.mu.Lock()
	defer s.mu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())
	job := &job{cancelFunc: cancel}
	s.jobs[name] = job

	timer := time.NewTimer(time.Duration(milliseconds) * time.Millisecond)

	go func() {
		global.Logger.Info("⚙️ After function started", zap.String("name", name))
		select {
		case <-timer.C:
			// Chạy callback chỉ 1 lần
			job.doneOnce.Do(func() {
				callback(ctx)

				// Cleanup sau khi chạy xong
				s.mu.Lock()
				delete(s.jobs, name)
				s.mu.Unlock()
			})

		case <-ctx.Done():
			timer.Stop()
			global.Logger.Info("🛑 Interval cancelled before execution", zap.String("name", name))
		}
	}()
}

// DeleteAfterFuc implements ICronjobService.
func (s *cronjobService) DeleteAfterFuc(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	job, exists := s.jobs[name]
	if !exists {
		global.Logger.Warn("⚠️ No interval found with the name", zap.String("name", name))
		return
	}

	job.cancelFunc()
	delete(s.jobs, name)

	global.Logger.Info("🧹 Interval cancelled", zap.String("name", name))
}
