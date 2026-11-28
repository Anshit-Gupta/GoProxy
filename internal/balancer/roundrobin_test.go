package balancer

import "testing"

func TestRoundRobin(t *testing.T) {

	// Arrange: prepare the data
	backends = []Backend{}
	current = -1

	Init([]string{
		"http://localhost:8081",
		"http://localhost:8082",
		"http://localhost:8083",
	})

	expected := []string{
		"http://localhost:8081",
		"http://localhost:8082",
		"http://localhost:8083",
		"http://localhost:8081",
	}

	for _, want := range expected {

		// Act: call the function being tested
		backend, healthy := Next()

		// Assert: verify the result
		if !healthy {
			t.Fatal("Expected a healthy backend")
		}

		if backend.Url != want {
			t.Errorf("Expected %s, got %s", want, backend.Url)
		}
	}
}

func TestSkipUnhealthyBackend(t *testing.T) {
	// Arrange: prepare the data
	backends = []Backend{}
	current = -1

	Init([]string{
		"http://localhost:8081",
		"http://localhost:8082",
		"http://localhost:8083",
	})
	backends[2].Health = false

	expected := []string{
		"http://localhost:8081",
		"http://localhost:8082",
		"http://localhost:8081",
		"http://localhost:8082",
	}

	for _, want := range expected {
		backend, healthy := Next()

		if !healthy {
			t.Fatal("Expected a healthy backend")
		}

		if backend.Url != want {
			t.Errorf("Expected %s, got %s", want, backend.Url)
		}
	}
}

func TestAllBackendsUnhealthy(t *testing.T) {
	backends = []Backend{}
	current = -1

	Init([]string{
		"http://localhost:8081",
		"http://localhost:8082",
		"http://localhost:8083",
	})

	for i := range backends {
		backends[i].Health = false
	}

	_, healthy := Next()

	if healthy {
		t.Fatal("Expected no healthy backends")
	}
}

func TestEmptyBackends(t *testing.T) {
	backends = []Backend{}
	current = -1

	_, healthy := Next()

	if healthy {
		t.Fatal("Expected no available backends")
	}
}
