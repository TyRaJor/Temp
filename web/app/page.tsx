import { useCallback, useMemo, useState } from "react";

enum Operation {
  OPERATION_UNSPECIFIED = 0,
  OPERATION_UPPERCASE = 1,
  OPERATION_LOWERCASE = 2,
  OPERATION_REVERSE = 3,
  OPERATION_TITLECASE = 4,
}

export default function Home() {
  const [text, setText] = useState("");
  const [op, setOp] = useState<Operation>(Operation.OPERATION_UPPERCASE);
  const [result, setResult] = useState<string>("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const opOptions = useMemo(
    () => [
      { value: Operation.OPERATION_UPPERCASE, label: "大写" },
      { value: Operation.OPERATION_LOWERCASE, label: "小写" },
      { value: Operation.OPERATION_REVERSE, label: "反转" },
      { value: Operation.OPERATION_TITLECASE, label: "首字母大写" },
    ],
    []
  );

  const handleSubmit = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await fetch("http://localhost:8080/text.v1.TextService/Transform", {
        method: "POST",
        headers: {
          "content-type": "application/json",
          "connect-protocol-version": "1",
        },
        body: JSON.stringify({ text, operation: op }),
      });
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      const data = (await res.json()) as { text: string };
      setResult(data.text ?? "");
    } catch (e: any) {
      setError(e?.message ?? "请求失败");
    } finally {
      setLoading(false);
    }
  }, [text, op]);

  return (
    <main style={{ maxWidth: 720, margin: "40px auto", padding: 16 }}>
      <h1>文本转换服务</h1>
      <div style={{ display: "flex", flexDirection: "column", gap: 12 }}>
        <textarea
          placeholder="输入文本"
          value={text}
          onChange={(e) => setText(e.target.value)}
          rows={6}
          style={{ width: "100%" }}
        />
        <div style={{ display: "flex", gap: 12, alignItems: "center" }}>
          <select
            value={op}
            onChange={(e) => setOp(Number(e.target.value) as Operation)}
          >
            {opOptions.map((o) => (
              <option key={o.value} value={o.value}>
                {o.label}
              </option>
            ))}
          </select>
          <button onClick={handleSubmit} disabled={loading}>
            {loading ? "处理中..." : "提交"}
          </button>
        </div>
        {error && <div style={{ color: "red" }}>{error}</div>}
        <div>
          <h3>结果</h3>
          <pre style={{ whiteSpace: "pre-wrap" }}>{result}</pre>
        </div>
      </div>
    </main>
  );
}


