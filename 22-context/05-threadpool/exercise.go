package threadpool

import (
    "context"
    "fmt"
    "sync"
)

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// Runnable represents a task that can be executed by the pool.
type Runnable interface {
    Run(context.Context) error
}

// ThreadPool defines a pool that runs tasks concurrently.
type ThreadPool interface {
    Run(Runnable)
    Close()
}

type threadPool struct {
    ctx    context.Context
    cancel context.CancelFunc

    mu     sync.Mutex
    cond   *sync.Cond
    tasks  []Runnable
    closed bool

    workers sync.WaitGroup
    once    sync.Once
    errors  chan error
}

// NewThreadPool creates a pool with n workers and an error channel.
func NewThreadPool(n int) (ThreadPool, chan error) {
    if n < 1 {
        n = 1
    }

    ctx, cancel := context.WithCancel(context.Background())

    pool := &threadPool{
        ctx:    ctx,
        cancel: cancel,
        tasks:  make([]Runnable, 0),
        errors: make(chan error, n),
    }
    pool.cond = sync.NewCond(&pool.mu)

    pool.workers.Add(n)
    for i := 0; i < n; i++ {
        go pool.worker()
    }

    return pool, pool.errors
}

// Run submits a task without waiting for it to finish.
func (p *threadPool) Run(task Runnable) {
    if task == nil {
        return
    }

    select {
    case <-p.ctx.Done():
        return
    default:
    }

    p.mu.Lock()
    defer p.mu.Unlock()

    if p.closed {
        return
    }

    p.tasks = append(p.tasks, task)
    p.cond.Signal()
}

// worker takes tasks from the queue and executes them.
func (p *threadPool) worker() {
    defer p.workers.Done()

    for {
        p.mu.Lock()

        for len(p.tasks) == 0 && !p.closed {
            p.cond.Wait()
        }

        if p.closed {
            p.mu.Unlock()
            return
        }

        task := p.tasks[0]
        p.tasks[0] = nil
        p.tasks = p.tasks[1:]
        p.mu.Unlock()

        if err := task.Run(p.ctx); err != nil {
            select {
            case p.errors <- err:
            default:
                fmt.Printf("thread pool: error channel full; dropping error: %v\n", err)
            }
        }
    }
}

// Close cancels running tasks and waits for all workers to stop.
func (p *threadPool) Close() {
    p.once.Do(func() {
        p.mu.Lock()
        p.closed = true
        p.tasks = nil
        p.cancel()
        p.cond.Broadcast()
        p.mu.Unlock()

        p.workers.Wait()
        close(p.errors)
    })
}
