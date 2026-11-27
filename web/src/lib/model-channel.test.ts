import assert from "node:assert/strict";
import test from "node:test";
import { directAIProviderForProtocol, modelChannelDefaultBaseUrls, modelChannelProtocolOptions } from "./model-channel";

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

test("built-in protocols retain default URLs", () => {
    assert.deepEqual(modelChannelDefaultBaseUrls, {
        openai: "https://api.openai.com",
        gemini: "https://generativelanguage.googleapis.com",
        grok2api: "",
        minimax: "https://metaso.cn/api/minimax",
        apimart: "https://api.apimart.ai/v1",
        autodl: "https://autodl.art",
        ark: "https://ark.cn-beijing.volces.com/api/v3",
        kie: "https://api.kie.ai/api/v1",
        mimo: "https://api.xiaomimimo.com",
    });
});

test("public parameter translation eligibility keeps exact protocol matching", () => {
    assert.equal(directAIProviderForProtocol("kie"), "kie");
    assert.equal(directAIProviderForProtocol("apimart"), "apimart");
    assert.equal(directAIProviderForProtocol("autodl"), "autodl");
    assert.equal(directAIProviderForProtocol("ark"), "ark");
    for (const protocol of ["openai", "gemini", "grok2api", "minimax", "mimo", "KIE", " kie ", "APIMart", "ARK", " ark ", "", "unknown"]) {
        assert.equal(directAIProviderForProtocol(protocol), null, protocol);
    }
});
