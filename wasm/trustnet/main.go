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
	c := make(chan struct{}, 0)
	js.Global().Set("createTrustNet", js.FuncOf(createTrustNet))
	js.Global().Set("loadTrustNet", js.FuncOf(loadTrustNet))
	js.Global().Set("getMostTrusted", js.FuncOf(getMostTrusted))
	js.Global().Set("deleteTrustNet", js.FuncOf(deleteTrustNet))
	<-c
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
