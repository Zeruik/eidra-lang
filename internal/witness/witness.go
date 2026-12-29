// Package witness is the common wire format, without evaluation logic.
package witness

import "encoding/json"

const (
	SelectorRule = "finite-role-selector/1"
	Schema       = "eidra.receipt/1"
	Rule         = "finite-int-bool/1"
	OutcomeRule  = "finite-int-result/1"
	GuardedRule  = "finite-guarded/1"
	ConsumerRule = "finite-consumer/1"
	MaxCases     = 4096
	MaxWork      = 1000000
)

type Dependency struct {
	Function      string `json:"function"`
	ReceiptDigest string `json:"receiptSha256"`
	Indices       []int  `json:"indices"`
}

type Selector struct {
	Helper   string   `json:"helper"`
	Alphabet []string `json:"alphabet"`
}
type Receipt struct {
	Schema      string      `json:"schema"`
	Rule        string      `json:"rule"`
	Edition     int         `json:"edition"`
	Source      string      `json:"sourceSha256"`
	Function    string      `json:"function"`
	Obligations []string    `json:"obligations"`
	Size        int         `json:"domainSize"`
	Accepted    int         `json:"admissible"`
	Rows        []string    `json:"rows"`
	Selector    *Selector   `json:"selector,omitempty"`
	Dependency  *Dependency `json:"dependency,omitempty"`
}

// Rows are in lexicographic parameter order. A dash marks a false precondition.
// Other entries encode a scalar, or ok(decimal) / error(code) under OutcomeRule.
func (r Receipt) Bytes() []byte {
	data, err := json.Marshal(r)
	if err != nil {
		panic(err)
	}
	return append(data, '\n')
}
