# 🎮 Puissance 4 – Jeu Web en Go

Une version moderne et interactive du célèbre **Puissance 4**, développée en **Go (Golang)** avec une interface entièrement en **HTML/CSS**.  
Le jeu se joue à deux joueurs directement depuis votre navigateur, avec un design soigné et des animations fluides.

---

## 🚀 Fonctionnalités

- 🧩 **Plateau dynamique** selon la difficulté choisie  
- 👥 **Deux joueurs** avec noms personnalisables  
- ⚙️ **Trois niveaux de difficulté** :
  - 🟢 *Facile* — 6 lignes × 7 colonnes  
  - 🟠 *Normale* — 6 lignes × 9 colonnes  
  - 🔴 *Difficile* — 7 lignes × 8 colonnes  
- 🧠 **Détection automatique du gagnant** (alignement de 4 jetons)  
- 🏁 **Écran de victoire animé** avec couleurs et logo  
- 🔄 **Bouton “Rejouer”** sans repasser par le menu  
- 🎨 **Interface moderne** avec effets lumineux, dégradés et responsive design  

---

## 🗂️ Structure du projet

├── main.go # Serveur Go et logique du jeu
├── static/
│ ├── style.css # Styles du jeu et du menu
│ ├── logo.png # Logo du jeu
│ ├── win_red.png # Image du joueur rouge gagnant
│ └── win_yellow.png # Image du joueur jaune gagnant
└── templates/
├── menu.html # Page d’accueil (choix des joueurs et difficulté)
└── index.html # Page du jeu principale

# ⚙️ Installation & Lancement

### 1️⃣ Cloner le projet
```bash
git clone https://github.com/<ton-utilisateur>/puissance4-go.git
cd puissance4-go

### 🕹️ Comment jouer

Entre les noms des joueurs et choisis une difficulté.
Clique sur “Commencer la partie”.
Chaque joueur joue à tour de rôle en cliquant sur les flèches ↓ au-dessus des colonnes.
Le premier à aligner 4 jetons horizontalement, verticalement ou en diagonale gagne la partie.
Un écran de victoire animé s’affiche selon le gagnant.
Clique sur “Rejouer” pour relancer une partie.

## MAQUETTE

![Maquette](/static/Capture%20d’écran%202025-10-20%20113607.png)