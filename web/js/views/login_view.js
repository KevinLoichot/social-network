import { navigate } from "../router.js";
import { login, getMe } from "../api.js";
import { connectWS, setCurrentUserId } from "../ws.js";
import { initSidebar } from "../sidebar.js";

// loginView renders the login form and handles authentication.
export function loginView() {
    const app = document.getElementById("app");

    app.innerHTML = `
        <div class="login-container">
            <button id="backHome">← Back to Home</button>

            <h1>Login</h1>

            <p id="errorMsg" style="color:red; font-weight:bold;"></p>

            <input type="text" id="identifier" placeholder="Email or Nickname" required>
            <input type="password" id="password" placeholder="Password" required>

            <button id="loginBtn">Login</button>

            <p>
                Don't have an account?
                <span id="goRegister" style="cursor:pointer; color:blue;">
                    Register
                </span>
            </p>
        </div>
    `;

    document.getElementById("backHome")
        .addEventListener("click", () => navigate("/"));

    document.getElementById("goRegister")
        .addEventListener("click", () => navigate("/register"));

    document.getElementById("loginBtn")
        .addEventListener("click", async () => {

            const identifier = document.getElementById("identifier").value.trim();
            const password = document.getElementById("password").value.trim();
            const errorMsg = document.getElementById("errorMsg");

            errorMsg.textContent = "";

            if (!identifier || !password) {
                errorMsg.textContent = "Identifier and password are required.";
                return;
            }

            try {
                await login(identifier, password);
                const user = await getMe();
                setCurrentUserId(user.id);
                connectWS();
                await initSidebar();
                navigate("/");

            } catch (err) {
                errorMsg.textContent = err.message;
            }
        });
}
