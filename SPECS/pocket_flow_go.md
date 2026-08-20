System Context: PocketFlowGo Code GenerationUse this specification as a strict rulebook when writing Go code using github.com/lalolv/PocketFlowGo.1. Framework Essence & Core Types 

PocketFlowGo is a minimalist workflow orchestrator. Node routing depends entirely on string actions returned by a node's lifecycle methods.Gopackage pocketflow

// Core State Maps
type Shared map[string]any // Global workflow state passed between nodes
type Params map[string]any // Node-specific static parameters

// Core Node Interface
type Node interface {
    SetParams(params Params)
    GetParams() Params
    GetSuccessors() map[string]Node
    Next(node Node, action string) Node
    Then(node Node) Node
    On(action string) *ConditionalTransition
    Prep(shared Shared) (any, error)
    Exec(prepRes any) (any, error)
    Post(shared Shared, prepRes, execRes any) (string, error)
    Run(shared Shared) (string, error)
}
2. Syntax Translation (Python Framework vs. PocketFlowGo)Always convert Python-style syntax into explicit Go method chains:Sequential Chain (>>): * Python: node_a >> node_bGo: nodeA.Then(nodeB)Conditional Routing (- "action" >>): * Python: node_a - "error" >> error_nodeGo: nodeA.On("error").Then(errorNode)3. Node & Flow Registry MatrixChoose the correct Struct factory based on requirements:ComponentSync ConstructorAsync Constructor (context.Context support)Standard / CustomNewBaseNode()NewAsyncNode(opts...)Inline LogicNewFuncNode(exec) / NewFuncNodeFull(prep, exec, post)Assign directly to AsyncNode fieldsRetry / FallbackNewRetryNode(opts...)NewAsyncNode(opts...)Batch ProcessingNewBatchNode(opts...)NewAsyncBatchNode() / NewAsyncParallelBatchNode()Flow OrchestratorNewFlow(startNode) / NewBatchFlow(startNode)NewAsyncFlow() / NewAsyncParallelBatchFlow()Available Configuration OptionsWithMaxRetries(n int)WithWait(d time.Duration)4. Strict Code Generation TemplatesPattern A: Inline Sequential Pipeline (Synchronous)Gopackage main

import pf "github.com/lalolv/PocketFlowGo"

func main() {
    node1 := pf.NewFuncNode(func(prepRes any) (any, error) {
        return "payload", nil // Default tracking action is "default"
    })
    
    node2 := pf.NewFuncNode(func(prepRes any) (any, error) {
        data := prepRes.(string)
        return data + "_processed", nil
    })

    node1.Then(node2)

    flow := pf.NewFlow(node1)
    shared := pf.Shared{}
    _, err := flow.Run(shared)
}
Pattern B: Full Lifecycle Conditional RouterGopackage main

import pf "github.com/lalolv/PocketFlowGo"

func main() {
    router := pf.NewFuncNodeFull(
        func(s pf.Shared) (any, error) { return s["input"], nil }, // Prep
        func(p any) (any, error) { return p.(int) * 2, nil },       // Exec
        func(s pf.Shared, p, e any) (string, error) {              // Post
            res := e.(int)
            if res > 100 { return "high", nil }
            return "low", nil
        },
    )

    highNode := pf.NewFuncNode(func(p any) (any, error) { return nil, nil })
    lowNode := pf.NewFuncNode(func(p any) (any, error) { return nil, nil })

    router.On("high").Then(highNode)
    router.On("low").Then(lowNode)

    flow := pf.NewFlow(router)
    flow.Run(pf.Shared{"input": 60})
}
Pattern C: Resilient Node with Fallback ProcessingGopackage main

import (
    "errors"
    "time"
    pf "github.com/lalolv/PocketFlowGo"
)

func main() {
    node := pf.NewRetryNode(
        pf.WithMaxRetries(3),
        pf.WithWait(100 * time.Millisecond),
    )
    
    node.ExecFunc = func(prepRes any) (any, error) {
        return nil, errors.New("fail")
    }
    
    node.ExecFallbackFunc = func(prepRes any, err error) (any, error) {
        return "fallback_value", nil
    }

    flow := pf.NewFlow(node)
    flow.Run(pf.Shared{})
}
Pattern D: Asynchronous Parallel EngineGopackage main

import (
    "context"
    pf "github.com/lalolv/PocketFlowGo"
)

func main() {
    node := pf.NewAsyncParallelBatchNode()
    
    node.PrepFunc = func(ctx context.Context, s pf.Shared) (any, error) {
        return []any{"task1", "task2"}, nil // Must return array/slice for batch processing
    }
    
    node.ExecFunc = func(ctx context.Context, item any) (any, error) {
        taskName := item.(string)
        return "done_" + taskName, nil // Runs concurrently inside independent Goroutines
    }
    
    node.PostFunc = func(ctx context.Context, s pf.Shared, prepRes, execRes any) (string, error) {
        return "default", nil
    }

    flow := pf.NewAsyncFlow(node)
    _, err := flow.RunAsync(context.Background(), pf.Shared{})
}
5. Core Errors to HandleWhen implementing validation logic, verify failures against these explicit package errors:pf.ErrNodeNotFoundpf.ErrActionNotFoundpf.ErrMaxRetriesExceededpf.ErrNilNodepf.ErrNoStartNode