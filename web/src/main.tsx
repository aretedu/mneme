import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App";
import "@fontsource-variable/geologica";
import "@fontsource-variable/playfair-display";
import "./styles.css";
import { startSmoothScroll } from "./lib/smoothScroll";

startSmoothScroll();

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
