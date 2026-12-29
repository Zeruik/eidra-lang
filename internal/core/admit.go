package core

// Only parameter intervals participate. A Result target would make domain
// rejection indistinguishable from an identically named application error.
func (c *checker) checkAdmit(e *Expr) {
	target := Target{e.Value, e.NameLoc}
	f := c.pureTarget(&target, "admit")
	e.Value = target.Name
	if len(e.Args) != len(f.Params) {
		panic(Error("E1308", "type", e.Loc, "%s takes %d arguments, got %d", e.Value, len(f.Params), len(e.Args)))
	}
	c.checkLabels(e, f)
	bounded := false
	for i, b := range f.Params {
		require(e.Args[i].Loc, e.Args[i].Type, b.Type)
		bounded = bounded || b.Range != nil
	}
	if !bounded {
		panic(Error("E1329", "type", e.NameLoc, "admit needs an Int interval on %s", e.Value).Suggest("Call this function directly."))
	}
	if f.Return.Payload() != "" {
		panic(Error("E1330", "type", e.NameLoc, "admit requires a plain return type, found %s", f.Return).Suggest("Keep application errors separate from domain rejection."))
	}
	e.Type = "Result<" + f.Return + ">"
	if f.Return == Int {
		e.Type = IntResult
	}
}
