import { navigate } from "../router.js";
import {
    getPosts,
    getCategories,
    getMe,
    createPost,
    logout
} from "../api.js";
import { disconnectWS } from "../ws.js";
import { clearSidebar } from "../sidebar.js";
import { closeAllPanels } from "./chat_view.js";

/*MARK: homeView 
	renders the main page: post list, category filter, 
	auth controls, and post creation form.*/
export async function homeView() {
    const app = document.getElementById("app");

	//1) render what's visible for all
    app.innerHTML = `
        <div class="top-bar">
            <div class="left">
                <h2 style="cursor:pointer" id="logo">For Rhum</h2>
            </div>
            <div class="right" id="authArea"></div>
        </div>

        <div id="protectedArea"></div>
    `;

    document.getElementById("logo")
        .addEventListener("click", () => navigate("/"));

    const authArea = document.getElementById("authArea");
    const protectedArea = document.getElementById("protectedArea");

    let user = null;

    try {
        user = await getMe();
    } catch (_) {}

	//2) render what's visible for a visitor
	if (!user) {
		authArea.innerHTML = `
			<button id="loginBtn">Login</button>
			<button id="registerBtn">Register</button>
		`;

		document.getElementById("loginBtn")
			.addEventListener("click", () => navigate("/login"));

		document.getElementById("registerBtn")
			.addEventListener("click", () => navigate("/register"));

		return;
	}
	//3) render what's visible for logged user
	authArea.innerHTML = `
		<button id="logoutBtn">Logout</button>
	`;

	document.getElementById("logoutBtn")
		.addEventListener("click", async () => {
		await logout();
		closeAllPanels();
		disconnectWS();
		clearSidebar();
		navigate("/");
	});

	protectedArea.innerHTML = `
		<div class="middle">
			<select id="categoryFilter">
				<option value="">Select by category</option>
			</select>
		</div>

		<div id=createPostArea>
			<button id="togglePostForm">+ New Post</button>
			<div id="postForm" style="display:none;">
				<input type="text" id="postTitle" placeholder="Post title">
				<textarea id="postContent" placeholder="Post content"></textarea>
				<div id="categoriesCheckboxes"></div>
				<button id="submitPost">Publish</button>
			</div>
		</div>

		<h2>Latest Posts</h2>
		<div id="postsContainer"></div>
	`;

	//4) only now we upload the data
	await loadCategories();
	await loadCategoriesCheckboxes();
	await loadPosts();

	//5) the forms
	document.getElementById("togglePostForm")
		.addEventListener("click", () => {
			const form = document.getElementById("postForm");
			form.style.display =
				form.style.display === "none" ? "block" : "none";
	});

	document.getElementById("submitPost")
		.addEventListener("click", async () => {
			const title = document.getElementById("postTitle").value;
			const content = document.getElementById("postContent").value;

			const selected = [...document.querySelectorAll(
				"#categoriesCheckboxes input:checked"
			)].map(cb => parseInt(cb.value));

			await createPost(title, content, selected);
			navigate("/");
	});

}


/*MARK: loadPosts 
	fetches all posts and renders them as cards in the posts container.*/
async function loadPosts() {
    const container = document.getElementById("postsContainer");
    container.innerHTML = "Loading...";

    const posts = await getPosts();

    if (!posts || posts.length === 0) {
        container.innerHTML = "<p>No posts yet.</p>";
        return;
    }

    container.innerHTML = posts.map(post => `
        <div class="post-card">
            <h3>${post.title}</h3>
            <p>${post.content.slice(0, 120)}</p>
            <div class="post-reactions">
                <span>👍 ${post.likes ?? 0}</span>
                <span>👎 ${post.dislikes ?? 0}</span>
            </div>
            <button data-id="${post.id}" class="openThread">
                Open Thread
            </button>
        </div>
    `).join("");

    document.querySelectorAll(".openThread")
        .forEach(btn => {
            btn.addEventListener("click", () => {
                navigate("/thread?id=" + btn.dataset.id);
            });
        });
}

/*MARK: loadCategories 
	fetches all categories and populates the filter dropdown.*/
async function loadCategories() {
    const select = document.getElementById("categoryFilter");
    const categories = await getCategories();

    categories.forEach(cat => {
        const opt = document.createElement("option");
        opt.value = cat.id;
        opt.textContent = cat.name;
        select.appendChild(opt);
    });
}

/* loadCategoriesCheckboxes fetches all categories and 
	renders them as checkboxes for post creation.*/
async function loadCategoriesCheckboxes() {
    const container = document.getElementById("categoriesCheckboxes");
    const categories = await getCategories();

    container.innerHTML = categories.map(cat => `
        <label>
            <input type="checkbox" value="${cat.id}">
            ${cat.name}
        </label>
    `).join("");
}
