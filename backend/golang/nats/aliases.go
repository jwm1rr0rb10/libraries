package nats

import "github.com/nats-io/nats.go"

// Type aliases for nats-go types.
// This keeps the public API of the library clean and consistent without forcing users to import nats-go directly.
type (
	Msg             = nats.Msg
	JSOpt           = nats.JSOpt
	PublishOption   = nats.PubOpt
	SubscribeOption = nats.SubOpt
	Subscription    = nats.Subscription
	AckWait         = nats.AckWait
	MaxWait         = nats.MaxWait
)

// Storage and retention policy constants re-exported for convenience.
const (
	FileStorage   = nats.FileStorage
	MemoryStorage = nats.MemoryStorage

	LimitsPolicy    = nats.LimitsPolicy
	InterestPolicy  = nats.InterestPolicy
	WorkQueuePolicy = nats.WorkQueuePolicy

	DiscardOld = nats.DiscardOld
	DiscardNew = nats.DiscardNew
)

// Common option constructors and error variables re-exported so users can use them without importing nats-go.
var (
	ReconnectWait           = nats.ReconnectWait
	MaxReconnects           = nats.MaxReconnects
	Timeout                 = nats.Timeout
	AckNone                 = nats.AckNone
	AckAll                  = nats.AckAll
	AckExplicit             = nats.AckExplicit
	Bind                    = nats.Bind
	UserCredentials         = nats.UserCredentials
	UserInfo                = nats.UserInfo
	Token                   = nats.Token
	MaxAckPending           = nats.MaxAckPending
	DeliverAll              = nats.DeliverAll
	DeliverLast             = nats.DeliverLast
	DeliverLastPerSubject   = nats.DeliverLastPerSubject
	DeliverNew              = nats.DeliverNew
	Durable                 = nats.Durable
	ManualAck               = nats.ManualAck
	OrderedConsumer         = nats.OrderedConsumer
	InactiveThreshold       = nats.InactiveThreshold
	ErrConnectionClosed     = nats.ErrConnectionClosed
	ErrConsumerNameRequired = nats.ErrConsumerNameRequired
	ErrStreamNameRequired   = nats.ErrStreamNameRequired
	ErrConsumerNotFound     = nats.ErrConsumerNotFound
	ErrTimeout              = nats.ErrTimeout
)
