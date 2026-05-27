// app.js — registers all SPA routes and performs the initial render.
import { registerRoute, renderRoute } from "./router.js";
import { homeView } from "./views/home_view.js";
import { loginView } from "./views/login_view.js";
import { registerView } from "./views/register_view.js";
import { threadView } from "./views/thread_view.js";
import { renderSidebar, initSidebar } from "./sidebar.js";
import { connectWS, setCurrentUserId } from "./ws.js";
import { getMe } from "./api.js";

registerRoute("/", homeView);
registerRoute("/login", loginView);
registerRoute("/register", registerView);
registerRoute("/thread", threadView);

async function init() {
  try {
    const user = await getMe();
    setCurrentUserId(user.id);
    connectWS();
    await initSidebar();
  } catch {
    // not connected — no WebSocket
  }

  renderRoute();
  window.addEventListener('presence', renderSidebar);
}

init();
