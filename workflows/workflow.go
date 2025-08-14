package workflows

import (
	"fmt"
	"go-temporal/activities"
	"time"

	"github.com/expr-lang/expr"
	"go.temporal.io/sdk/workflow"
)

// Edge defines a connection between nodes
type Edge struct {
	Source    string
	Target    string
	Condition string
}

// ExecuteUserWorkflow runs nodes according to edges and supports branching via Condition nodes.
func ExecuteUserWorkflow(ctx workflow.Context, payload map[string]interface{}) error {
	logger := workflow.GetLogger(ctx)

	// --- Parse nodes ---
	nodesRaw, ok := payload["nodes"]
	if !ok {
		return fmt.Errorf("payload missing nodes")
	}
	nodesList, ok := nodesRaw.([]interface{})
	if !ok {
		return fmt.Errorf("nodes wrong type")
	}
	nodes := make(map[string]map[string]interface{})
	for _, n := range nodesList {
		node, ok := n.(map[string]interface{})
		if !ok {
			continue
		}
		id, _ := node["id"].(string)
		nodes[id] = node
	}

	// --- Parse edges ---
	edgesRaw, _ := payload["edges"].([]interface{})
	var edges []Edge
	for _, e := range edgesRaw {
		edgeMap, ok := e.(map[string]interface{})
		if !ok {
			continue
		}
		condition := ""
		if edgeMap["condition"] != nil {
			condition, _ = edgeMap["condition"].(string)
		}
		edges = append(edges, Edge{
			Source:    fmt.Sprintf("%v", edgeMap["source"]),
			Target:    fmt.Sprintf("%v", edgeMap["target"]),
			Condition: fmt.Sprintf("%v", condition),
		})
	}

	// results stores outputs of previous nodes
	results := make(map[string]interface{})

	// Keep track of visited nodes to avoid infinite loops
	visited := make(map[string]bool)

	// Start from the first node in the list
	if len(nodesList) == 0 {
		return fmt.Errorf("no nodes to execute")
	}
	startID, _ := nodesList[0].(map[string]interface{})["id"].(string)

	err := executeNode(ctx, startID, nodes, edges, results, visited)
	if err != nil {
		return err
	}

	logger.Info("Workflow finished", "results", results)
	time.Sleep(10 * time.Millisecond) // let logs flush
	return nil
}

func executeNode(ctx workflow.Context, nodeID string, nodes map[string]map[string]interface{}, edges []Edge, results map[string]interface{}, visited map[string]bool) error {
	logger := workflow.GetLogger(ctx)

	if visited[nodeID] {
		logger.Warn("Skipping already visited node", "nodeID", nodeID)
		return nil
	}
	visited[nodeID] = true

	node := nodes[nodeID]
	if node == nil {
		return fmt.Errorf("node %s not found", nodeID)
	}

	data, _ := node["data"].(map[string]interface{})
	label, _ := data["label"].(string)

	switch label {
	case "HTTP":
		options := workflow.ActivityOptions{StartToCloseTimeout: time.Minute}
		actCtx := workflow.WithActivityOptions(ctx, options)

		var res string
		if err := workflow.ExecuteActivity(actCtx, activities.HTTPActivity, data).Get(actCtx, &res); err != nil {
			return err
		}
		results[nodeID] = map[string]interface{}{
			"len":     len(res),
			"body":    res,
			"success": true,
		}
		logger.Info("HTTP done", "nodeID", nodeID)

	case "Delay":
		options := workflow.ActivityOptions{StartToCloseTimeout: time.Minute}
		actCtx := workflow.WithActivityOptions(ctx, options)

		var ok bool
		if err := workflow.ExecuteActivity(actCtx, activities.DelayActivity, data).Get(actCtx, &ok); err != nil {
			return err
		}
		results[nodeID] = map[string]interface{}{
			"success": ok,
		}
		logger.Info("Delay done", "nodeID", nodeID)

	case "Condition":
		expression, _ := data["expression"].(string)
		env := map[string]interface{}{
			"results": results,
		}

		prog, err := expr.Compile(expression, expr.Env(env))
		if err != nil {
			return err
		}
		output, err := expr.Run(prog, env)
		if err != nil {
			return err
		}
		boolResult, _ := output.(bool)
		results[nodeID] = map[string]interface{}{
			"branchTaken": boolResult,
		}
		logger.Info("Condition evaluated", "nodeID", nodeID, "result", boolResult)

		// Branch execution
		nextTargets := getTargetsForCondition(edges, nodeID, boolResult)
		for _, target := range nextTargets {
			if err := executeNode(ctx, target, nodes, edges, results, visited); err != nil {
				return err
			}
		}
		return nil // do not follow normal sequential order after branching

	default:
		logger.Warn("Unknown node type", "nodeID", nodeID)
	}

	// Follow next edges (normal flow, not condition)
	nextTargets := getTargets(edges, nodeID)
	for _, target := range nextTargets {
		if err := executeNode(ctx, target, nodes, edges, results, visited); err != nil {
			return err
		}
	}

	return nil
}

func getTargets(edges []Edge, sourceID string) []string {
	var targets []string
	for _, e := range edges {
		if e.Source == sourceID && e.Condition == "" {
			targets = append(targets, e.Target)
		}
	}
	return targets
}

func getTargetsForCondition(edges []Edge, sourceID string, branch bool) []string {
	var targets []string
	branchStr := fmt.Sprintf("%v", branch)
	for _, e := range edges {
		if e.Source == sourceID && e.Condition == branchStr {
			targets = append(targets, e.Target)
		}
	}
	return targets
}
