import type {
  ExtensionAPI,
  ExtensionContext,
} from "@earendil-works/pi-coding-agent";
import { spawnSync } from "node:child_process";
import { randomUUID } from "node:crypto";

export default function (pi: ExtensionAPI) {
  const exe = process.env.SABLIER_PI_EXE ?? "";
  if (!exe || !process.env.SABLIER_RUN_ID) return;

  let turn: string | undefined;
  let warned = false;
  function send(ctx: ExtensionContext, event: string, data = {}) {
    const input = JSON.stringify({ event, cwd: ctx.cwd, ...data });
    const result = spawnSync(exe, ["hook", "pi"], {
      input,
      stdio: ["pipe", "ignore", "pipe"],
      timeout: 1500,
      killSignal: "SIGKILL",
      windowsHide: true,
    });
    if (
      !warned &&
      (result.error || result.status !== 0 || result.stderr?.length)
    ) {
      warned = true;
      process.stderr.write("sablier: could not save a Pi event\n");
    }
  }

  pi.on("session_start", (_event, ctx) => {
    send(ctx, "session_start", {
      session_id: ctx.sessionManager.getSessionId(),
      model: ctx.model?.id,
    });
  });
  pi.on("input", (event, ctx) => {
    if (event.source !== "extension") {
      send(ctx, "prompt", {
        prompt: event.text,
        queued: Boolean(event.streamingBehavior || turn),
      });
    }
  });
  pi.on("agent_start", (_event, ctx) => {
    turn = randomUUID();
    send(ctx, "agent_start", { turn_id: turn });
  });
  pi.on("agent_end", (event, ctx) => {
    if (!turn) return;
    const last = event.messages.findLast(
      (message) => message.role === "assistant",
    );
    const reason =
      last?.stopReason === "aborted"
        ? "interrupted"
        : last?.stopReason === "error"
          ? "error"
          : "done";
    send(ctx, "agent_end", { turn_id: turn, reason });
    turn = undefined;
  });
  pi.on("tool_execution_end", (event, ctx) => {
    if (event.durationMs !== undefined && !event.parentToolCallId) {
      send(ctx, "tool", {
        tool: event.toolName,
        duration_ms: Math.round(event.durationMs),
      });
    }
  });
  pi.on("session_shutdown", (_event, ctx) => {
    send(ctx, "session_end", { turn_id: turn });
    turn = undefined;
  });
}
