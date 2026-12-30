import { createRoot } from "react-dom/client";
import { App } from "./Home";
import "./style.css";

// Wails leaves the native context menu enabled in development.
document.oncontextmenu = (event) => event.preventDefault();

createRoot(document.getElementById("root")!).render(<App />);
