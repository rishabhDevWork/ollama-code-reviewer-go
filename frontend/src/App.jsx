// App.jsx
import { useState } from "react";
import "./App.css";

function App() {
  const [code, setCode] = useState("");
  const [review, setReview] = useState(null);
  const [loading, setLoading] = useState(false);

  const submitCode = async () => {
    if (!code.trim()) return; // 🔒 Prevent empty submissions
    setLoading(true);
    try {
      const res = await fetch("http://localhost:8080/review", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ language: "go", code }),
      });
      const data = await res.json();
      setReview(data);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="app">
      <h1>🚀 AI Code Reviewer</h1>
      <textarea
        placeholder="Paste or write your code here..."
        value={code}
        onChange={(e) => setCode(e.target.value)}
      />
      <button
        onClick={submitCode}
        disabled={loading || !code.trim()} // ✅ disabled if empty or loading
      >
        {loading ? "Reviewing..." : "Submit for Review"}
      </button>

      {review && (
        <div className="results">
          <div className="panel">
            <h2>📄 Original Code</h2>
            <pre>{code}</pre>
          </div>
          <div className="panel">
            <h2>✅ Review Result</h2>
            <p>
              <b>Rating:</b> {review.rating}
            </p>
            <h3>Issues</h3>
            {review.issues.map((issue, idx) => (
              <div key={idx} className="issue">
                <p>📌 {issue.issue}</p>
                <p className="severity">Severity: {issue.severity}</p>
                <p className="suggestion">Suggestion: {issue.suggestion}</p>
              </div>
            ))}
            <h3>Fixed Code</h3>
            <pre>{review.fixed_code}</pre>
          </div>
        </div>
      )}
    </div>
  );
}

export default App;
