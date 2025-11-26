// package utils

// import (
// 	"runtime"

// 	"golang.org/x/crypto/bcrypt"
// )

// var hashPool = make(chan struct{}, runtime.NumCPU())

// func HashPassword(password string) ([]byte, error) {

// 	hashPool <- struct{}{}
// 	defer func() { <-hashPool }()

// 	return bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

// }

package utils

import (
	"runtime"

	"golang.org/x/crypto/bcrypt"
)

type hashJob struct {
	password string
	resp     chan hashResult
}

type hashResult struct {
	hash []byte
	err  error
}

var (
	workerCount = runtime.NumCPU() // or runtime.NumCPU()-1
	jobQueue    = make(chan hashJob, 1000)
)

func init() {
	for i := 0; i < workerCount; i++ {
		go hashWorker()
	}
}

func hashWorker() {
	for job := range jobQueue {
		hash, err := bcrypt.GenerateFromPassword([]byte(job.password), 6)
		job.resp <- hashResult{hash, err}
	}
}

func HashPasswordAsync(password string) ([]byte, error) {
	resp := make(chan hashResult, 1)
	jobQueue <- hashJob{password: password, resp: resp}
	result := <-resp
	return result.hash, result.err
}
