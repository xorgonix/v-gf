package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	pf "github.com/lalolv/PocketFlowGo"
	"virtual-date-copilot/internal/models"
)

const maxInt = 10
const minInt = 0

const judgeTemperature = 0.2
const generatorTemperature = 0.85

func clampInt(v int) int {
	if v > maxInt {
		return maxInt
	}
	if v < minInt {
		return minInt
	}
	return v
}

// extractJSONObject pulls the first {...} block out of a raw LLM response so
// chatty judge models that prepend or append prose still parse.
func extractJSONObject(s string) string {
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start >= 0 && end > start {
		return s[start : end+1]
	}
	return s
}

type JudgeInput struct {
	UserContent     string
	State           models.SessionState
	PreviousThought string
}

type JudgeOutput struct {
	Delta models.ChemistryDelta
}

type MutatorInput struct {
	State models.SessionState
	Delta models.ChemistryDelta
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

// TurnInput describes everything one conversational turn needs.
type TurnInput struct {
	PersonaConfig models.PersonaConfig
	State         models.SessionState
	Scenario      string
	UserContent   string
	History       []ChatMessage
	LastThought   string
}

func RunDateTurn(ctx context.Context, in TurnInput) (*models.FlowResult, error) {
	shared := pf.Shared{
		"userContent":     in.UserContent,
		"scenario":        in.Scenario,
		"personaConfig":   in.PersonaConfig,
		"state":           in.State,
		"previousThought": in.LastThought,
	}

	judgeNode := pf.NewFuncNodeFull(
		func(s pf.Shared) (any, error) {
			return JudgeInput{
				UserContent:     s["userContent"].(string),
				State:           s["state"].(models.SessionState),
				PreviousThought: s["previousThought"].(string),
			}, nil
		},
		func(p any) (any, error) {
			input := p.(JudgeInput)
			systemPrompt := CompileChemistryPrompt(input.State, input.PreviousThought)
			judgeMessages := make([]ChatMessage, len(in.History))
			copy(judgeMessages, in.History)
			judgeMessages = append(judgeMessages, ChatMessage{
				Role:    "user",
				Content: fmt.Sprintf("User's message: %s", input.UserContent),
			})

			resp, err := CallLLMJudge(ctx, systemPrompt, judgeMessages, 1000, judgeTemperature)
			if err != nil {
				return JudgeOutput{
					Delta: models.ChemistryDelta{
						DeltaWarmth:     0,
						DeltaTrust:      0,
						DeltaFlirtation: 0,
						DeltaIrritation: 0,
						Thought:         fmt.Sprintf("Error during judgment: %v", err),
					},
				}, nil
			}

			var delta models.ChemistryDelta
			if err := json.Unmarshal([]byte(extractJSONObject(resp)), &delta); err != nil {
				delta = models.ChemistryDelta{
					DeltaWarmth:     0,
					DeltaTrust:      0,
					DeltaFlirtation: 0,
					DeltaIrritation: 0,
					Thought:         strings.TrimSpace(resp),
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
			genMessages := make([]ChatMessage, len(in.History))
			copy(genMessages, in.History)
			genMessages = append(genMessages, ChatMessage{
				Role:    "user",
				Content: in.UserContent,
			})

			resp, err := CallLLM(ctx, systemPrompt, genMessages, 2000, generatorTemperature)
			if err != nil {
				return nil, fmt.Errorf("persona generation failed: %w", err)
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
