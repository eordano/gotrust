// Copyright (C) 2026 Esteban Ordano
// Copyright (C) 2020 Alexander Cobleigh — original TrustNet implementation
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"fmt"
	trustnet "git.decent.foundation/claude/trustnet/pkg/trustnet"
	"sync"
	"syscall/js"
)

var (
	trustNetInstances = make(map[string]*trustnet.TrustNet)
	instanceCounter   = 0
	mutex             sync.Mutex
)

func main() {
	c := make(chan struct{})
	js.Global().Set("createTrustNet", js.FuncOf(createTrustNet))
	js.Global().Set("createTrustNetWithOpts", js.FuncOf(createTrustNetWithOpts))
	js.Global().Set("loadTrustNet", js.FuncOf(loadTrustNet))
	js.Global().Set("getMostTrusted", js.FuncOf(getMostTrusted))
	js.Global().Set("getRankings", js.FuncOf(getRankings))
	js.Global().Set("getAllTrusted", js.FuncOf(getAllTrusted))
	js.Global().Set("isFirstOrder", js.FuncOf(isFirstOrder))
	js.Global().Set("deleteTrustNet", js.FuncOf(deleteTrustNet))
	<-c
}

// createTrustNetWithOpts exposes the full Appleseed parameter set. Fields left
// out of the object fall back to the library defaults.
func createTrustNetWithOpts(this js.Value, args []js.Value) interface{} {
	o := args[0]
	opts := trustnet.TrustNetOpts{}

	if v := o.Get("threshold"); !v.IsUndefined() && !v.IsNull() {
		opts.Threshold = v.Float()
	}
	if v := o.Get("initialEnergy"); !v.IsUndefined() && !v.IsNull() {
		opts.InitialEnergy = v.Float()
	}
	if v := o.Get("spreadingFactor"); !v.IsUndefined() && !v.IsNull() {
		opts.SpreadingFactor = v.Float()
	}
	if v := o.Get("convergence"); !v.IsUndefined() && !v.IsNull() {
		opts.Convergence = v.Float()
	}
	if v := o.Get("maxIterations"); !v.IsUndefined() && !v.IsNull() {
		opts.MaxIterations = v.Int()
	}

	return js.ValueOf(register(trustnet.NewTrustNet(opts)))
}

func register(tn *trustnet.TrustNet) string {
	mutex.Lock()
	defer mutex.Unlock()
	instanceID := fmt.Sprintf("trustnet_%d", instanceCounter)
	trustNetInstances[instanceID] = tn
	instanceCounter++
	return instanceID
}

func lookup(args []js.Value) (*trustnet.TrustNet, bool) {
	mutex.Lock()
	defer mutex.Unlock()
	tn, ok := trustNetInstances[args[0].String()]
	return tn, ok
}

// getRankings returns every non-zero trust rank as an id -> rank object. The
// visualisation needs the magnitudes, not just the selected set.
func getRankings(this js.Value, args []js.Value) interface{} {
	tn, ok := lookup(args)
	if !ok {
		return js.ValueOf("Error: TrustNet instance not found")
	}
	out := js.Global().Get("Object").New()
	for id, rank := range tn.GetRankings() {
		out.Set(id, rank)
	}
	return out
}

func getAllTrusted(this js.Value, args []js.Value) interface{} {
	tn, ok := lookup(args)
	if !ok {
		return js.ValueOf("Error: TrustNet instance not found")
	}
	return toJSArray(tn.GetAllTrusted())
}

// isFirstOrder reports whether the graph reduced to direct edges from the root,
// in which case Appleseed is skipped and the edge weights are the ranking.
func isFirstOrder(this js.Value, args []js.Value) interface{} {
	tn, ok := lookup(args)
	if !ok {
		return js.ValueOf("Error: TrustNet instance not found")
	}
	return js.ValueOf(tn.IsFirstOrder)
}

func toJSArray(items []string) js.Value {
	arr := js.Global().Get("Array").New(len(items))
	for i, v := range items {
		arr.SetIndex(i, v)
	}
	return arr
}

func createTrustNet(this js.Value, args []js.Value) interface{} {
	threshold := args[0].Float()
	tn := trustnet.NewTrustNet(trustnet.TrustNetOpts{Threshold: threshold})

	mutex.Lock()
	instanceID := fmt.Sprintf("trustnet_%d", instanceCounter)
	trustNetInstances[instanceID] = tn
	instanceCounter++
	mutex.Unlock()

	return js.ValueOf(instanceID)
}

func loadTrustNet(this js.Value, args []js.Value) interface{} {
	instanceID := args[0].String()
	rootID := args[1].String()
	assignmentsJS := args[2]
	distrustedJS := args[3]

	mutex.Lock()
	tn, exists := trustNetInstances[instanceID]
	mutex.Unlock()

	if !exists {
		return js.ValueOf("Error: TrustNet instance not found")
	}

	assignments := make([]trustnet.TrustAssignment, assignmentsJS.Length())
	for i := 0; i < assignmentsJS.Length(); i++ {
		assignment := assignmentsJS.Index(i)
		assignments[i] = trustnet.TrustAssignment{
			Src:    assignment.Get("Src").String(),
			Dst:    assignment.Get("Dst").String(),
			Weight: assignment.Get("Weight").Float(),
		}
	}

	distrusted := make([]string, distrustedJS.Length())
	for i := 0; i < distrustedJS.Length(); i++ {
		distrusted[i] = distrustedJS.Index(i).String()
	}

	err := tn.Load(rootID, assignments, distrusted)
	if err != nil {
		return js.ValueOf(err.Error())
	}
	return js.ValueOf(true)
}

func getMostTrusted(this js.Value, args []js.Value) interface{} {
	instanceID := args[0].String()

	mutex.Lock()
	tn, exists := trustNetInstances[instanceID]
	mutex.Unlock()

	if !exists {
		return js.ValueOf("Error: TrustNet instance not found")
	}

	mostTrusted := tn.GetMostTrusted()
	result := js.Global().Get("Array").New(len(mostTrusted))
	for i, v := range mostTrusted {
		result.SetIndex(i, v)
	}
	return result
}

func deleteTrustNet(this js.Value, args []js.Value) interface{} {
	instanceID := args[0].String()

	mutex.Lock()
	delete(trustNetInstances, instanceID)
	mutex.Unlock()

	return js.ValueOf(true)
}
