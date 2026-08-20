package engine

import (
	"context"
	"encoding/json"
	"fmt"

	pf "github.com/lalolv/PocketFlowGo"
	"virtual-date-copilot/internal/models"
)

const maxInt = 10
const minInt = 0

func clampInt(v int) int {
	if v > maxInt {
		return maxInt
	}
	if v < minInt {
		return minInt
	}
	return v
}

type JudgeInput struct {
	UserContent string
	State       models.SessionState
}

type JudgeOutput struct {
	Delta models.ChemistryDelta
}

type MutatorInput struct {
	State  models.SessionState
	Delta  models.ChemistryDelta
}

type MutatorOutput struct {
	State models.SessionState
}

type GeneratorInput struct {
	State    models.SessionState
	Config   models.PersonaConfig
	Scenario string
}

type PersistInput struct {
	PersonaResponse string
	State           models.SessionState
	Delta           models.ChemistryDelta
}

func RunDateTurn(app interface{}, sessionID string, personaConfig models.PersonaConfig, state models.SessionState, scenario string, userContent string) (*models.FlowResult, error) {
	shared := pf.Shared{
		"app":            app,
		"sessionID":      sessionID,
		"userContent":    userContent,
		"scenario":       scenario,
		"personaConfig":  personaConfig,
		"state":          state,
	}

	judgeNode := pf.NewFuncNodeFull(
		func(s pf.Shared) (any, error) {
			return JudgeInput{
				UserContent: s["userContent"].(string),
				State:       s["state"].(models.SessionState),
			}, nil
		},
		func(p any) (any, error) {
			input := p.(JudgeInput)
			systemPrompt := CompileChemistryPrompt(input.State)
			messages := []ChatMessage{
				{Role: "user", Content: fmt.Sprintf("User's message: %s", input.UserContent)},
			}

			resp, err := CallLLM(context.Background(), systemPrompt, messages, 1000)
			if err != nil {
				return JudgeOutput{
					Delta: models.ChemistryDelta{
						DeltaWarmth:    0,
						DeltaTrust:      0,
						DeltaFlirtation: 0,
						DeltaIrritation:  0,
						Thought:          fmt.Sprintf("Error during judgment: %v", err),
					},
				}, nil
			}

			var delta models.ChemistryDelta
			if err := json.Unmarshal([]byte(resp), &delta); err != nil {
				delta = models.ChemistryDelta{
					DeltaWarmth:    0,
					DeltaTrust:      0,
					DeltaFlirtation: 0,
					DeltaIrritation:  0,
					Thought:          resp,
				}
			}

			return JudgeOutput{Delta: delta}, nil
		},
		func(s pf.Shared, _, execRes any) (string, error) {
			s["judgeOutput"] = execRes.(JudgeOutput)
			return "default", nil
		},
	)

	stateMutatorNode := pf.NewFuncNodeFull(
		func(s pf.Shared) (any, error) {
			judgeOut := s["judgeOutput"].(JudgeOutput)
			st := s["state"].(models.SessionState)
			return MutatorInput{
				State: st,
				Delta: judgeOut.Delta,
			}, nil
		},
		func(p any) (any, error) {
			input := p.(MutatorInput)
			st := input.State
			delta := input.Delta

			st.Warmth = clampInt(st.Warmth + delta.DeltaWarmth)
			st.Trust = clampInt(st.Trust + delta.DeltaTrust)
			st.Flirtation = clampInt(st.Flirtation + delta.DeltaFlirtation)
			st.Irritation = clampInt(st.Irritation + delta.DeltaIrritation)
			st.TurnCount++
			st.ActiveMood = computeMood(st)

			return MutatorOutput{State: st}, nil
		},
		func(s pf.Shared, _, execRes any) (string, error) {
			s["newState"] = execRes.(MutatorOutput).State
			return "default", nil
		},
	)

	llmGeneratorNode := pf.NewFuncNodeFull(
		func(s pf.Shared) (any, error) {
			st := s["newState"].(models.SessionState)
			config := s["personaConfig"].(models.PersonaConfig)
			scenario := s["scenario"].(string)
			return GeneratorInput{
				State:    st,
				Config:   config,
				Scenario: scenario,
			}, nil
		},
		func(p any) (any, error) {
			input := p.(GeneratorInput)
			systemPrompt := CompileDatePrompt(input.Config, input.State, input.Scenario)
			messages := []ChatMessage{
				{Role: "user", Content: "Continue the conversation naturally."},
			}

			resp, err := CallLLM(context.Background(), systemPrompt, messages, 2000)
			if err != nil {
				return fmt.Sprintf("Error: %v", err), nil
			}
			return resp, nil
		},
		func(s pf.Shared, _, execRes any) (string, error) {
			s["personaResponse"] = execRes.(string)
			return "default", nil
		},
	)

	persistNode := pf.NewFuncNodeFull(
		func(s pf.Shared) (any, error) {
			judgeOut := s["judgeOutput"].(JudgeOutput)
			newState := s["newState"].(models.SessionState)
			response := s["personaResponse"].(string)
			return PersistInput{
				PersonaResponse: response,
				State:           newState,
				Delta:           judgeOut.Delta,
			}, nil
		},
		func(p any) (any, error) {
			input := p.(PersistInput)
			return &models.FlowResult{
				ResponseText:     input.PersonaResponse,
				ThoughtMonologue: input.Delta.Thought,
				NewState:         input.State,
			}, nil
		},
		func(s pf.Shared, _, execRes any) (string, error) {
			s["flowResult"] = execRes
			return "default", nil
		},
	)

	judgeNode.Then(stateMutatorNode)
	stateMutatorNode.Then(llmGeneratorNode)
	llmGeneratorNode.Then(persistNode)

	flow := pf.NewFlow(judgeNode)
	_, err := flow.Run(shared)
	if err != nil {
		return nil, fmt.Errorf("pipeline error: %w", err)
	}

	result, ok := shared["flowResult"].(*models.FlowResult)
	if !ok {
		return nil, fmt.Errorf("flow did not produce a result")
	}

	return result, nil
}

func computeMood(s models.SessionState) string {
	if s.Irritation >= 7 {
		return "Annoyed"
	}
	if s.Flirtation >= 7 {
		return "Playfully Flirty"
	}
	if s.Warmth >= 7 {
		return "Warm and Invested"
	}
	if s.Trust >= 7 {
		return "Genuinely Open"
	}
	return "Casually Curious"
}
