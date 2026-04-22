import { navigate } from "../router.js";
import { register } from "../api.js";

// registerView renders the registration form and handles account creation.
export function registerView() {
    const app = document.getElementById("app");

    app.innerHTML = `
        <div class="register-container">
            <button id="backHome">← Back to Home</button>

            <h1>Create Account</h1>

            <p id="errorMsg" style="color:red; font-weight:bold;"></p>

            <input type="text" id="username" placeholder="Username" required>
            <input type="text" id="firstName" placeholder="First Name" required>
            <input type="text" id="lastName" placeholder="Last Name" required>
            <input type="number" id="age" placeholder="Age" required>
            <select id="gender" required>
                <option value="">Select Gender</option>
                <option value="male">Male</option>
                <option value="female">Female</option>
                <option value="other">Other</option>
            </select>
            <input type="email" id="email" placeholder="Email" required>
            <input type="password" id="password" placeholder="Password" required>

            <button id="registerBtn">Register</button>

            <p>
                Already have an account?
                <span id="goLogin" style="cursor:pointer; color:blue;">
                    Login
                </span>
            </p>
        </div>
    `;

    document.getElementById("backHome")
        .addEventListener("click", () => navigate("/"));

    document.getElementById("goLogin")
        .addEventListener("click", () => navigate("/login"));

    document.getElementById("registerBtn")
        .addEventListener("click", async () => {

            const username  = document.getElementById("username").value.trim();
            const firstName = document.getElementById("firstName").value.trim();
            const lastName  = document.getElementById("lastName").value.trim();
            const age       = parseInt(document.getElementById("age").value);
            const gender    = document.getElementById("gender").value;
            const email     = document.getElementById("email").value.trim();
            const password  = document.getElementById("password").value.trim();
            const errorMsg  = document.getElementById("errorMsg");

            errorMsg.textContent = "";

            if (!username || !firstName || !lastName || !age || !gender || !email || !password) {
                errorMsg.textContent = "All fields are required.";
                return;
            }

            try {
                await register(username, email, password, firstName, lastName, age, gender);
                navigate("/login");

            } catch (err) {
                errorMsg.textContent = err.message;
            }
        });
}
