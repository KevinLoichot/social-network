# Real-Time Forum - Timeline

> Démarrage : 2026-03-03 | Dernière mise à jour : 2026-03-30

---

## ETAT AU 2026-03-30 — PROJET TERMINÉ ✅

| Composant                              | Etat | Notes                                                                  |
| -------------------------------------- | ---- | ---------------------------------------------------------------------- |
| Setup Go, structure, HTTP server       | ✅   |                                                                        |
| Schema SQLite complet                  | ✅   | Migrations 001–005 : tables complètes + colonne `read` sur messages    |
| Register API                           | ✅   | Tous les champs requis par l'énoncé                                    |
| Login API                              | ✅   | Login par nickname OU email                                            |
| Sessions/cookies, logout               | ✅   |                                                                        |
| Middleware auth                        | ✅   | RequireAuth + InjectUser                                               |
| Topics (list, create, detail)          | ✅   |                                                                        |
| Comments (list, create)                | ✅   |                                                                        |
| Reactions (like/dislike)               | ✅   | Affiché sur les cards de post en home                                  |
| Routes → API JSON                      | ✅   | Toutes les routes converties                                           |
| SPA frontend                           | ✅   | Router JS, vues home/login/register/thread                             |
| WebSocket backend                      | ✅   | Client, Hub, ServeWS, route /ws, auth cookie                           |
| Messages privés backend                | ✅   | Save, GetConversation, GetConversationSummaries, MarkAsRead            |
| Messages privés routes                 | ✅   | /api/messages, /api/messages/conversations, /api/messages/read         |
| Messages privés frontend               | ✅   | chat_view.js, openChat, scroll infini (throttle), format heure fr      |
| Multi-panels chat simultanés           | ✅   | Plusieurs conversations ouvertes en même temps, état par panel         |
| Online/offline tracking                | ✅   | Broadcast connect/disconnect, presenceEvent, user_list au connect      |
| Sidebar tous les users                 | ✅   | Online (vert) / offline (gris), tri dernier msg > alphabétique         |
| Notifications nouveau message          | ✅   | Badge rouge, clearNotification à l'ouverture, filtre self-notif        |
| Historique messages (scroll infini)    | ✅   | 10 messages au chargement, throttle 500ms, scroll vers le haut         |
| Marquer comme lu à l'ouverture         | ✅   | POST /api/messages/read à l'openChat, badge effacé                     |
| Pré-population notifications au login | ✅   | Depuis /api/messages/conversations au chargement de la sidebar         |
| Affichage likes/dislikes sur posts     | ✅   | Compteurs visibles sur les cards home                                  |
| Logout complet                         | ✅   | disconnectWS + clearSidebar + fermeture panels                         |
| Bug port hardcodé corrigé              | ✅   | Utilise window.location.host                                           |
| CSS / UX                               | ✅   | Sidebar fixe droite, chat panels flottants, badges, logo               |

---

## REPARTITION PAR MODULE

```
Setup + DB + Auth  ████████████████  100%  ✅ DONE
Routes JSON API    ████████████████  100%  ✅ DONE
SPA frontend       ████████████████  100%  ✅ DONE
WebSocket + Chat   ████████████████  100%  ✅ DONE
Notifications      ████████████████  100%  ✅ DONE
Fix bugs + Polish  ████████████████  100%  ✅ DONE
```

---

## CHECKLIST FONCTIONNALITÉS (AUDIT)

- [x] Packages autorisés respectés (gorilla/ws, sqlite3, bcrypt, uuid)
- [x] Register : nickname, age, gender, first name, last name, email, password
- [x] Login : nickname OU email + password
- [x] Logout depuis n'importe quelle page
- [x] Créer un post
- [x] Commenter un post
- [x] Réactions (like/dislike) sur les posts avec affichage des compteurs
- [x] Section users online/offline visible en permanence
- [x] Tri users par dernier message puis alphabétique
- [x] Envoyer un message privé
- [x] Format message : heure (fr) + username
- [x] Réception message en temps réel (WebSocket)
- [x] Notification nouveau message (badge rouge)
- [x] Historique : 10 derniers messages au chargement
- [x] Scroll vers le haut → charger 10 de plus (throttle 500ms)
- [x] Marquer conversation comme lue à l'ouverture
- [x] Plusieurs panels de chat simultanés
