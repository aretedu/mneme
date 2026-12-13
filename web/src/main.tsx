import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App";
import "@fontsource-variable/alumni-sans";
import "@fontsource-variable/golos-text";
import "./styles.css";
import { startSmoothScroll } from "./lib/smoothScroll";

startSmoothScroll();

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
