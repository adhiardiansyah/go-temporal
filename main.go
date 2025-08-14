package main

import (
	"context"
	"go-temporal/activities"
	"go-temporal/api"
	"go-temporal/workflows"
	"log"

	"github.com/gin-gonic/gin"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

func main() {
	// Temporal client
	c, err := client.Dial(client.Options{})
	if err != nil {
		log.Fatalln("unable to create Temporal client", err)
	}
	defer c.Close()

	// Worker: register workflow + activities
	w := worker.New(c, "examples-task-queue", worker.Options{})
	w.RegisterWorkflow(workflows.ExecuteUserWorkflow)
	w.RegisterActivity(activities.HTTPActivity)
	w.RegisterActivity(activities.DelayActivity)

	// Start worker in goroutine so same process runs HTTP server too (dev only)
	go func() {
		if err := w.Run(worker.InterruptCh()); err != nil {
			log.Fatalln("worker failed", err)
		}
	}()

	// Start API server
	r := gin.Default()
	r.POST("/start-workflow", func(ctx *gin.Context) {
		var payload map[string]interface{}
		if err := ctx.BindJSON(&payload); err != nil {
			ctx.JSON(400, gin.H{"error": err.Error()})
			return
		}

		// Basic validation (ensure nodes exist)
		if _, ok := payload["nodes"]; !ok {
			ctx.JSON(400, gin.H{"error": "missing nodes array"})
			return
		}

		workflowOptions := client.StartWorkflowOptions{
			ID:        "wf-" + api.RandString(8),
			TaskQueue: "examples-task-queue",
		}

		run, err := c.ExecuteWorkflow(context.Background(), workflowOptions, workflows.ExecuteUserWorkflow, payload)
		if err != nil {
			ctx.JSON(500, gin.H{"error": err.Error()})
			return
		}

		ctx.JSON(200, gin.H{"workflowId": run.GetID(), "runId": run.GetRunID()})
	})

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
