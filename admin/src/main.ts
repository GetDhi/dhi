import { mount } from "svelte";
import App from "./App.svelte";
import "./app.css";
import "katex/dist/katex.min.css";

const app = mount(App, { target: document.getElementById("app")! });
document.getElementById("loader")?.remove();

export default app;
