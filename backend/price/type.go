package price

import (
	"fmt"
	"strings"
	"time"
)

type Price struct {
	Name       string
	SystemName string
	Price      float64
	Time       time.Time
}

func (p Price) String() string {
	var sb strings.Builder
	sb.WriteString("Price [Name=")
	sb.WriteString(p.Name)
	sb.WriteString(", Price=")
	sb.WriteString(fmt.Sprintf("%f", p.Price))
	sb.WriteString(", Time=")
	sb.WriteString(p.Time.Format("2006-01-02 15:04:05"))
	sb.WriteString(", SystemName=")
	sb.WriteString(p.SystemName)
	sb.WriteString("]")

	return sb.String()
}

func NewPrice(name, systemName string, price float64, t time.Time) Price {
	return Price{Name: name, SystemName: systemName, Price: price, Time: t}
}
