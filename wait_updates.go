package bot

import (
	"context"
	"sync"
	"time"

	"github.com/go-telegram/bot/models"
)

type queuedUpdate struct {
	update *models.Update
	// claim is set for polled updates.
	claim *pollClaim
	// dispatched and requestDone are set for webhook updates. dispatched is an
	// unbuffered handoff to the waiting request.
	dispatched  chan<- struct{}
	requestDone <-chan struct{}
}

type updatesRun struct {
	ctx        context.Context
	handlerCtx context.Context
	webhook    bool
	queue      chan queuedUpdate
	done       chan struct{}
}

// detachedContext preserves values from parent without propagating its
// deadline or cancellation (Go 1.18 equivalent of context.WithoutCancel).
type detachedContext struct {
	parent context.Context
}

func (detachedContext) Deadline() (time.Time, bool) {
	return time.Time{}, false
}

func (detachedContext) Done() <-chan struct{} {
	return nil
}

func (detachedContext) Err() error {
	return nil
}

func (c detachedContext) Value(key any) any {
	return c.parent.Value(key)
}

func (b *Bot) start(ctx context.Context, webhook bool) {
	if ctx.Err() != nil {
		return
	}
	if b.workers <= 0 {
		// The errors handler is user code. Run it apart so that a block or a
		// runtime.Goexit there cannot hold up or end the caller.
		go b.error("cannot start bot without update workers")
		return
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	handlerCtx := runCtx
	var cancelHandlers context.CancelFunc
	if b.shutdownGrace > 0 {
		handlerCtx, cancelHandlers = context.WithCancel(detachedContext{parent: ctx})
		defer cancelHandlers()
	}

	run := &updatesRun{
		ctx:        runCtx,
		handlerCtx: handlerCtx,
		webhook:    webhook,
		done:       make(chan struct{}),
	}
	if !b.beginUpdates(run) {
		return
	}
	defer b.endUpdates()

	var polling, workers, handlers sync.WaitGroup
	if !webhook {
		polling.Add(1)
		go func() {
			defer polling.Done()
			defer cancel()
			pollingDone, ok := b.acquirePolling(runCtx)
			if !ok {
				return
			}
			defer b.releasePolling(pollingDone)
			b.getUpdates(runCtx, run.queue)
		}()
	}
	workers.Add(b.workers)
	for i := 0; i < b.workers; i++ {
		go func() {
			defer workers.Done()
			b.waitUpdates(run, &handlers)
		}()
	}

	waitAll := func() {
		workers.Wait()
		// The last worker may have exited through a user callback. Wake any
		// producer waiting for a handoff before waiting for running handlers.
		cancel()
		polling.Wait()
		handlers.Wait()
	}
	if b.shutdownGrace <= 0 {
		waitAll()
		return
	}

	allDone := make(chan struct{})
	go func() {
		waitAll()
		close(allDone)
	}()

	select {
	case <-allDone:
		return
	case <-runCtx.Done():
	}

	select {
	case <-allDone:
		return
	default:
	}

	timer := time.NewTimer(b.shutdownGrace)
	defer timer.Stop()
	select {
	case <-allDone:
	case <-timer.C:
		cancelHandlers()
	}
}

func (b *Bot) beginUpdates(run *updatesRun) bool {
	for run.ctx.Err() == nil {
		b.updatesMx.Lock()
		previous := b.updatesRun
		if previous == nil {
			run.queue = make(chan queuedUpdate, b.updatesChanCap)
			b.updatesRun = run
			b.updatesMx.Unlock()
			return true
		}
		b.updatesMx.Unlock()
		select {
		case <-previous.done:
		case <-run.ctx.Done():
			return false
		}
	}
	return false
}

func (b *Bot) endUpdates() {
	b.updatesMx.Lock()
	run := b.updatesRun
	b.updatesRun = nil
	b.updatesMx.Unlock()
	close(run.done)
}

func (b *Bot) acquirePolling(ctx context.Context) (chan struct{}, bool) {
	done := make(chan struct{})
	for ctx.Err() == nil {
		b.updatesMx.Lock()
		previous := b.pollingDone
		if previous == nil {
			b.pollingDone = done
			b.updatesMx.Unlock()
			return done, true
		}
		b.updatesMx.Unlock()
		select {
		case <-previous:
		case <-ctx.Done():
			return nil, false
		}
	}
	return nil, false
}

func (b *Bot) releasePolling(done chan struct{}) {
	b.updatesMx.Lock()
	if b.pollingDone == done {
		b.pollingDone = nil
	}
	b.updatesMx.Unlock()
	close(done)
}

func (b *Bot) waitUpdates(run *updatesRun, handlers *sync.WaitGroup) {
	for {
		select {
		case <-run.ctx.Done():
			return
		case item := <-run.queue:
			handler, ok := b.prepareUpdate(run, item)
			if !ok {
				continue
			}
			invoke := func() {
				defer handlers.Done()
				handler(run.handlerCtx, b, item.update)
			}
			handlers.Add(1)
			if b.notAsyncHandlers {
				invoke()
			} else {
				go invoke()
			}
		}
	}
}

func (b *Bot) prepareUpdate(run *updatesRun, item queuedUpdate) (HandlerFunc, bool) {
	if run.webhook {
		// The request answers 200 once it receives this handoff, so from here
		// on the update must reach its handler even if the run stops.
		select {
		case item.dispatched <- struct{}{}:
		case <-run.ctx.Done():
			return nil, false
		case <-item.requestDone:
			return nil, false
		}
	} else if run.ctx.Err() != nil || !item.claim.take() {
		// Leave it to be polled again: the run is stopping, or the poller has
		// already given up on it.
		return nil, false
	}

	return applyMiddlewares(b.findHandler(item.update), b.middlewares...), true
}
