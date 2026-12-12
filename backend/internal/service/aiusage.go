package service

// AIUsagePricing задаёт оценочные цены AI-провайдера за 1M токенов (рубли).
// Используется для юнит-экономики AI-запросов (ТЗ 1.1 §27.3–27.5):
// estimated_cost = input_tokens/1e6 * price_in + output_tokens/1e6 * price_out.
type AIUsagePricing struct {
	InputPerMillionRub  float64
	OutputPerMillionRub float64
}

func (p AIUsagePricing) Estimate(inputTokens, outputTokens *int) *float64 {
	if p.InputPerMillionRub <= 0 && p.OutputPerMillionRub <= 0 {
		return nil
	}
	var input, output float64
	if inputTokens != nil {
		input = float64(*inputTokens)
	}
	if outputTokens != nil {
		output = float64(*outputTokens)
	}
	cost := input*p.InputPerMillionRub/1_000_000 + output*p.OutputPerMillionRub/1_000_000
	return &cost
}
