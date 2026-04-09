package nats

import (
	"strings"
	"time"

	"github.com/jwm1rr0rb10/libraries/backend/golang/errors"
	"github.com/nats-io/nats.go"
)

// StreamOption is a functional option for configuring a JetStream stream.
type StreamOption func(config *nats.StreamConfig)

// WithName sets the name of the stream.
func WithName(name string) StreamOption {
	return func(c *nats.StreamConfig) { c.Name = name }
}

// WithDescription sets a human-readable description for the stream.
func WithDescription(desc string) StreamOption {
	return func(c *nats.StreamConfig) { c.Description = desc }
}

// WithSubjects sets the subjects (or subject wildcards) that the stream will capture.
func WithSubjects(subjects ...string) StreamOption {
	return func(c *nats.StreamConfig) { c.Subjects = subjects }
}

// WithRetention sets the retention policy (Limits, Interest, WorkQueue).
func WithRetention(retention nats.RetentionPolicy) StreamOption {
	return func(c *nats.StreamConfig) { c.Retention = retention }
}

// WithMaxConsumers limits the maximum number of consumers on this stream.
func WithMaxConsumers(maxConsumers int) StreamOption {
	return func(c *nats.StreamConfig) { c.MaxConsumers = maxConsumers }
}

// WithMaxMsgs limits the total number of messages stored in the stream.
func WithMaxMsgs(maxMsgs int64) StreamOption {
	return func(c *nats.StreamConfig) { c.MaxMsgs = maxMsgs }
}

// WithMaxBytes limits the total size of the stream in bytes.
func WithMaxBytes(maxBytes int64) StreamOption {
	return func(c *nats.StreamConfig) { c.MaxBytes = maxBytes }
}

// WithDiscard sets the discard policy (old or new messages).
func WithDiscard(discard nats.DiscardPolicy) StreamOption {
	return func(c *nats.StreamConfig) { c.Discard = discard }
}

// WithDiscardNewPerSubject enables discarding new messages per subject when limits are reached.
func WithDiscardNewPerSubject(flag bool) StreamOption {
	return func(c *nats.StreamConfig) { c.DiscardNewPerSubject = flag }
}

// WithMaxAge sets the maximum age of messages in the stream.
func WithMaxAge(maxAge time.Duration) StreamOption {
	return func(c *nats.StreamConfig) { c.MaxAge = maxAge }
}

// WithMaxMsgsPerSubject limits messages per subject.
func WithMaxMsgsPerSubject(maxMsgsPerSubject int64) StreamOption {
	return func(c *nats.StreamConfig) { c.MaxMsgsPerSubject = maxMsgsPerSubject }
}

// WithMaxMsgSize sets the maximum size of any single message.
func WithMaxMsgSize(maxMsgSize int32) StreamOption {
	return func(c *nats.StreamConfig) { c.MaxMsgSize = maxMsgSize }
}

// WithStorage selects File or Memory storage backend.
func WithStorage(storage nats.StorageType) StreamOption {
	return func(c *nats.StreamConfig) { c.Storage = storage }
}

// WithReplicas sets the replication factor (number of copies across the cluster).
func WithReplicas(replicas int) StreamOption {
	return func(c *nats.StreamConfig) { c.Replicas = replicas }
}

// WithNoAck disables acknowledgements for this stream.
func WithNoAck(flag bool) StreamOption {
	return func(c *nats.StreamConfig) { c.NoAck = flag }
}

// WithTemplate sets a template name for the stream.
func WithTemplate(template string) StreamOption {
	return func(c *nats.StreamConfig) { c.Template = template }
}

// WithDuplicates sets the duplicate window duration.
func WithDuplicates(duplicates time.Duration) StreamOption {
	return func(c *nats.StreamConfig) { c.Duplicates = duplicates }
}

// WithPlacement sets placement constraints for the stream.
func WithPlacement(placement *nats.Placement) StreamOption {
	return func(c *nats.StreamConfig) { c.Placement = placement }
}

// WithMirror configures the stream as a mirror of another stream.
func WithMirror(mirror *nats.StreamSource) StreamOption {
	return func(c *nats.StreamConfig) { c.Mirror = mirror }
}

// WithSources configures the stream as a source of other streams.
func WithSources(sources ...*nats.StreamSource) StreamOption {
	return func(c *nats.StreamConfig) { c.Sources = sources }
}

// WithSealed marks the stream as sealed (no more messages can be added).
func WithSealed(flag bool) StreamOption {
	return func(c *nats.StreamConfig) { c.Sealed = flag }
}

// WithDenyDelete prevents deletion of messages.
func WithDenyDelete(flag bool) StreamOption {
	return func(c *nats.StreamConfig) { c.DenyDelete = flag }
}

// WithDenyPurge prevents purging of messages.
func WithDenyPurge(flag bool) StreamOption {
	return func(c *nats.StreamConfig) { c.DenyPurge = flag }
}

// WithAllowRollup allows rollup (compact) operations.
func WithAllowRollup(flag bool) StreamOption {
	return func(c *nats.StreamConfig) { c.AllowRollup = flag }
}

// WithRePublish configures republishing of messages to another subject.
func WithRePublish(republish *nats.RePublish) StreamOption {
	return func(c *nats.StreamConfig) { c.RePublish = republish }
}

// WithAllowDirect enables direct get requests for the stream.
func WithAllowDirect(flag bool) StreamOption {
	return func(c *nats.StreamConfig) { c.AllowDirect = flag }
}

// WithMirrorDirect enables direct get requests for mirrored streams.
func WithMirrorDirect(flag bool) StreamOption {
	return func(c *nats.StreamConfig) { c.MirrorDirect = flag }
}

// CreateStream creates or updates a JetStream stream.
// If the stream already exists (ErrStreamNameAlreadyInUse), the call is considered successful.
// Subjects are automatically prefixed with the stream name if they don't already start with it.
func (c *Client) CreateStream(name string, options ...StreamOption) error {
	config := &nats.StreamConfig{
		Name: name,
	}

	for _, option := range options {
		option(config)
	}

	if config.Name == "" {
		return errors.New("stream name cannot be empty")
	}

	if len(config.Subjects) == 0 {
		return errors.New("at least one subject must be specified")
	}

	// Ensure subjects are prefixed with stream name (common best practice for namespacing)
	var targetSubjects []string
	for _, subject := range config.Subjects {
		if !strings.HasPrefix(subject, name) {
			subject = name + "." + subject
		}
		targetSubjects = append(targetSubjects, subject)
	}
	config.Subjects = targetSubjects

	_, err := c.js.AddStream(config)
	if err != nil {
		if errors.Is(err, nats.ErrStreamNameAlreadyInUse) {
			return nil
		}
		return errors.Wrap(err, "js.AddStream")
	}

	return nil
}
