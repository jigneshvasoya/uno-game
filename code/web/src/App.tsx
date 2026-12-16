import { useEffect, useState } from "react";

// Placeholder until the screens from DES-002 are built. It shows that the
// event stream from the server is connected and what state the table is in.
export function App() {
  const [state, setState] = useState<string>("connecting");

  useEffect(() => {
    const events = new EventSource("/api/events");
    events.addEventListener("view", (e) => {
      const view = JSON.parse((e as MessageEvent<string>).data) as { state: string };
      setState(view.state);
    });
    events.onerror = () => setState("reconnecting");
    return () => events.close();
  }, []);

  return (
    <main>
      <h1>UNO</h1>
      <p>Table: {state}</p>
    </main>
  );
}
