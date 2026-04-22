const routes = {};

// registerRoute maps a path to a view function.
export function registerRoute(path, view) {
    routes[path] = view;
}

// navigate pushes a new history entry and renders the matching view.
export function navigate(path) {
    history.pushState({}, "", path);
    renderRoute();
}

// renderRoute looks up the current path in the route table and calls the matching view.
export function renderRoute() {
    const path = window.location.pathname;
    const view = routes[path];

    if (!view) {
        document.getElementById("app").innerHTML = "<h1>404</h1>";
        return;
    }

    view();
}

// Re-render on browser back/forward navigation.
window.addEventListener("popstate", renderRoute);
