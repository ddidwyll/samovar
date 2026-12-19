package scripts

func PerformCollectPreTreatment(args args, apply applyFn) {
	apply("collect_type", "BODY")
	apply("collect_value", 0)
	isStable := args.MustGet("session_state.is_mid_stable")
	if !isStable.EqStr("true") {
		// debug(isStable.String(), "session_state.is_mid_stable")
		return
	}
	diff := args.MustGet("session_state.mid_stable_diff")
	if diff.IsInt() && diff.ToInt() > 2 {
		apply("client_desired_state.script_mode", "idle")
	}
	bottomTemp := args.MustGet("device_state.t_btm")
	if !bottomTemp.IsInt() {
		debug(bottomTemp.String(), "device_state.t_btm")
		return
	}
	refluxRatio := args.MustGet("session_state.min_reflux_ratio")
	if !refluxRatio.IsFlt() || refluxRatio.ToInt() <= 0 {
		debug(refluxRatio.String(), "session_state.min_reflux_ratio")
		return
	}
	netPower := args.MustGet("session_state.net_power")
	if !netPower.IsInt() {
		debug(netPower.String(), "session_state.net_power")
		return
	}
	maxCollect := args.MustGet("session_state.max_collect")
	if !maxCollect.IsInt() {
		debug(maxCollect.String(), "session_state.max_collect")
		return
	}
	coef := 1.0
	switch {
	case bottomTemp.ToInt() > 975:
		coef = 5.5
	case bottomTemp.ToInt() > 970:
		coef = 5.0
	case bottomTemp.ToInt() > 965:
		coef = 4.5
	case bottomTemp.ToInt() > 960:
		coef = 4.0
	case bottomTemp.ToInt() > 955:
		coef = 3.5
	case bottomTemp.ToInt() > 950:
		coef = 3.0
	case bottomTemp.ToInt() > 935:
		coef = 2.8
	case bottomTemp.ToInt() > 925:
		coef = 2.5
	case bottomTemp.ToInt() > 910:
		coef = 2.2
	case bottomTemp.ToInt() > 900:
		coef = 2.0
	case bottomTemp.ToInt() > 880:
		coef = 1.9
	case bottomTemp.ToInt() > 860:
		coef = 1.7
	case bottomTemp.ToInt() > 840:
		coef = 1.5
	case bottomTemp.ToInt() > 820:
		coef = 1.3
	case bottomTemp.ToInt() > 800:
		coef = 1.1
	}
	collectGH := calcCollectGHByRefluxRatio(netPower.ToFlt(), refluxRatio.ToFlt()*coef)
	collectPerc := calcCollectPercByCollectGH(collectGH, maxCollect.ToInt())
	if collectPerc > 0 && collectPerc < 50 {
		apply("collect_value", collectPerc)
	} else {
		apply("client_desired_state.script_mode", "idle")
		return
	}
	// TODO: stop at btm temp > 99.0 ??
}
