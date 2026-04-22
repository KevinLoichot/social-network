# -------------------------------
# Variables globales
# -------------------------------
COMPOSE_FILE = docker-compose.yml
ENV_FILE = ../.env

# -------------------------------
# Commandes principales: "make <command>"
# -------------------------------

# Construire l'image et lancer le conteneur au premier plan (logs visibles)
up:
	docker compose --env-file $(ENV_FILE) -f $(COMPOSE_FILE) up --build

# Construire et lancer en arrière-plan (détaché)
up-detach:
	docker compose --env-file $(ENV_FILE) -f $(COMPOSE_FILE) up -d --build

# Arrêter le conteneur (mais le garder existant, prêt à redémarrer)
stop:
	docker compose --env-file $(ENV_FILE) -f $(COMPOSE_FILE) stop

# Redémarrer un conteneur déjà créé (après un stop)
start:
	docker compose --env-file $(ENV_FILE) -f $(COMPOSE_FILE) start

# Arrêter ET supprimer le conteneur (mais garder les volumes et l'image)
down:
	docker compose --env-file $(ENV_FILE) -f $(COMPOSE_FILE) down

# Supprimer explicitement le conteneur (après un stop)
rm:
	docker compose --env-file $(ENV_FILE) -f $(COMPOSE_FILE) rm -f

# Reconstruire l'image sans utiliser le cache
rebuild:
	docker compose --env-file $(ENV_FILE) -f $(COMPOSE_FILE) build --no-cache

# -------------------------------
# Outils de suivi
# -------------------------------

# Suivre les logs en temps réel
logs:
	docker compose --env-file $(ENV_FILE) -f $(COMPOSE_FILE) logs -f

# Voir l'état des conteneurs (status, ports, etc.)
ps:
	docker compose --env-file $(ENV_FILE) -f $(COMPOSE_FILE) ps
