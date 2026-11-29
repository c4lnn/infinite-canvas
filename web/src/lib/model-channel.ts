export const modelChannelProtocols = [
    { value: "openai", label: "OpenAI" },
    { value: "gemini", label: "Gemini" },
    { value: "grok2api", label: "Grok2API" },
    { value: "minimax", label: "MiniMax & METASO" },
    { value: "apimart", label: "APIMart" },
    { value: "autodl", label: "AutoDL" },
    { value: "ark", label: "火山方舟" },
    { value: "kie", label: "KIE" },
    { value: "mimo", label: "MiMo" },
] as const;

export type ModelChannelProtocol = (typeof modelChannelProtocols)[number]["value"];
export const modelChannelProtocolOptions = modelChannelProtocols.map(({ value, label }) => ({ label, value }));
