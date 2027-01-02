package ast

import "github.com/sqlc-dev/sqlc/internal/sql/format"

type RangeFunction struct {
	Tag NodeTag[RangeFunction] `json:"tag"`

	Lateral    bool `json:"lateral"`
	Ordinality bool `json:"ordinality"`
	// Offset names the relation GoogleSQL's WITH OFFSET adds next to the
	// function's, holding each element's position. It is nil without one.
	Offset     *string `json:"offset,omitempty"`
	IsRowsfrom bool    `json:"is_rowsfrom"`
	Functions  *List   `json:"functions,omitempty"`
	Alias      *Alias  `json:"alias,omitempty"`
	Coldeflist *List   `json:"coldeflist,omitempty"`
}

func (n *RangeFunction) Pos() int {
	return 0
}

func (n *RangeFunction) Format(buf *TrackedBuffer, d format.Dialect) {
	if n == nil {
		return
	}
	if n.Lateral {
		buf.WriteString("LATERAL ")
	}
	n.formatFunctions(buf, d)
	if n.Ordinality {
		buf.WriteString(" WITH ORDINALITY")
	}
	if n.Alias != nil {
		buf.WriteString(" AS ")
		buf.astFormat(n.Alias, d)
	}
	if n.Offset != nil {
		buf.WriteString(" WITH OFFSET AS ")
		buf.WriteString(d.QuoteIdent(*n.Offset))
	}
}

func (n *RangeFunction) formatFunctions(buf *TrackedBuffer, d format.Dialect) {
	if n.IsRowsfrom {
		buf.WriteString("ROWS FROM (")
		buf.astFormat(n.Functions, d)
		buf.WriteString(")")
		return
	}
	if call := n.SplitCall(); call != nil {
		buf.astFormat(call, d)
		return
	}
	buf.astFormat(n.Functions, d)
}

// SplitCall returns the call a FROM item was written as when it holds several
// functions without saying ROWS FROM: an unnest of several arrays, which is
// held as a call for each. It returns nil for any other item.
func (n *RangeFunction) SplitCall() *FuncCall {
	calls := n.calls()
	if n.IsRowsfrom || len(calls) < 2 {
		return nil
	}
	merged := *calls[0]
	merged.Args = &List{}
	for _, call := range calls {
		merged.Args.Items = append(merged.Args.Items, call.Args.Items...)
	}
	return &merged
}

// calls returns the function calls of the item, each of which an engine may
// report on its own or paired with its column definitions.
func (n *RangeFunction) calls() []*FuncCall {
	if n.Functions == nil {
		return nil
	}
	var calls []*FuncCall
	for _, item := range n.Functions.Items {
		if pair, ok := item.(*List); ok && len(pair.Items) > 0 {
			item = pair.Items[0]
		}
		if call, ok := item.(*FuncCall); ok && call.Args != nil {
			calls = append(calls, call)
		}
	}
	return calls
}
