package messagebus_test

import (
	"context"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/nats-io/nats.go"

	messagebus "github.com/manovaspace/orbit-kit/messagebus"
	"github.com/manovaspace/orbit-kit/messagebus/bustest"
)

func TestConformanceNATS(t *testing.T) {
	url := os.Getenv("TEST_NATS_URL")
	if url == "" {
		t.Skip("needs TEST_NATS_URL")
	}

	bustest.Conformance(t, func(t *testing.T) messagebus.Bus {
		before := natsStreams(t, url)
		bus, err := messagebus.New(messagebus.Config{URL: url, Source: "conformance", Version: "1"})
		if err != nil {
			t.Fatalf("connect nats: %v", err)
		}
		t.Cleanup(func() {
			_ = bus.Close()
			for name := range natsStreams(t, url) {
				if before[name] {
					continue
				}
				deleteNATSStream(t, url, name)
			}
		})
		return bus
	})
}

func TestNATSPublishBeforeSubscribeCreatesStream(t *testing.T) {
	url := os.Getenv("TEST_NATS_URL")
	if url == "" {
		t.Skip("needs TEST_NATS_URL")
	}

	domain := bustest.UniqueDomain()
	subject := domain + ".thing.created"
	before := natsStreams(t, url)
	bus, err := messagebus.New(messagebus.Config{URL: url, Source: "issue-9", Version: "1"})
	if err != nil {
		t.Fatalf("connect nats: %v", err)
	}
	defer func() {
		_ = bus.Close()
		if !before[domain] {
			deleteNATSStream(t, url, domain)
		}
	}()

	env, err := messagebus.NewEnvelope(subject, []byte(`{"n":1}`), "issue-9", "1")
	if err != nil {
		t.Fatalf("new envelope: %v", err)
	}
	if err := bus.Publish(t.Context(), subject, env); err != nil {
		t.Fatalf("publish before subscribe: %v", err)
	}
}

func TestNATSConcurrentFirstSubscriptionsAreIdempotent(t *testing.T) {
	url := os.Getenv("TEST_NATS_URL")
	if url == "" {
		t.Skip("needs TEST_NATS_URL")
	}

	domain := bustest.UniqueDomain()
	const count = 8
	before := natsStreams(t, url)
	bus, err := messagebus.New(messagebus.Config{URL: url, Source: "issue-9", Version: "1"})
	if err != nil {
		t.Fatalf("connect nats: %v", err)
	}
	defer func() {
		_ = bus.Close()
		if !before[domain] {
			deleteNATSStream(t, url, domain)
		}
	}()

	start := make(chan struct{})
	errs := make(chan error, count)
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			subject := fmt.Sprintf("%s.item%d.created", domain, i)
			errs <- bus.Subscribe(t.Context(), subject, func(context.Context, messagebus.Envelope) error { return nil })
		}(i)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Errorf("concurrent first subscribe: %v", err)
		}
	}
}

func natsStreams(t *testing.T, url string) map[string]bool {
	t.Helper()
	nc, err := nats.Connect(url, nats.Timeout(5*time.Second))
	if err != nil {
		t.Fatalf("nats connect: %v", err)
	}
	defer nc.Close()

	js, err := nc.JetStream()
	if err != nil {
		t.Fatalf("nats jetstream: %v", err)
	}
	names := make(map[string]bool)
	for name := range js.StreamNames() {
		names[name] = true
	}
	return names
}

func deleteNATSStream(t *testing.T, url, name string) {
	t.Helper()
	nc, err := nats.Connect(url, nats.Timeout(5*time.Second))
	if err != nil {
		t.Fatalf("nats connect: %v", err)
	}
	defer nc.Close()

	js, err := nc.JetStream()
	if err != nil {
		t.Fatalf("nats jetstream: %v", err)
	}
	if err := js.DeleteStream(name); err != nil {
		t.Fatalf("delete stream %q: %v", name, err)
	}
}
