import assert from "node:assert/strict";
import test from "node:test";
import { modelChannelProtocolOptions } from "./model-channel";

test("built-in protocol options retain upstream protocol labels and order", () => {
    assert.deepEqual(modelChannelProtocolOptions, [
        { label: "OpenAI", value: "openai" },
        { label: "Gemini", value: "gemini" },
        { label: "Grok2API", value: "grok2api" },
        { label: "MiniMax & METASO", value: "minimax" },
        { label: "APIMart", value: "apimart" },
        { label: "AutoDL", value: "autodl" },
        { label: "火山方舟", value: "ark" },
        { label: "KIE", value: "kie" },
        { label: "MiMo", value: "mimo" },
    ]);
});
