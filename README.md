# Microservices + OpenAPI + Arazzo

Trois microservices HTTP autonomes en Go — catalogue, panier et paiement — avec leurs contrats OpenAPI et des parcours métier Arazzo. Le but est de montrer comment décrire des API individuellement, puis raconter comment les appeler ensemble.

## Démarrer

Prérequis : Go 1.26+ (le module utilise Go 1.27) et [Arazzo Maestro](https://arazzo-maestro.dev/).

```sh
go test ./...
# Démarrer chaque service dans un terminal séparé :
go run ./cmd/catalog       # :8081
go run ./cmd/cart           # :8082
go run ./cmd/payment        # :8083
```

Chaque service expose `GET /health` et `GET /openapi.yaml`. Les contrats sont aussi versionnés dans `contracts/`.

## Contrats et parcours

- `contracts/catalog.yaml` — catalogue, lecture d’un produit.
- `contracts/cart.yaml` — ajout d’un article et total du panier.
- `contracts/payment.yaml` — traitement simulé d’un paiement (aucune donnée bancaire réelle).
- `workflows/shop.arazzo.yaml` — parcours de bout en bout : lire un produit, l’ajouter au panier, puis payer; les sorties d’une étape alimentent les suivantes.

Les URLs de `servers` sont locales par défaut. Les URLs des sources OpenAPI dans Arazzo sont relatives au fichier, ce qui permet au linter de résoudre les contrats sans réseau.

## Comment le projet fonctionne

Chaque dossier `cmd/<service>` lance un processus HTTP indépendant. Les handlers exposent les opérations du contrat correspondant; les exemples restent volontairement en mémoire et sans base de données pour garder l’attention sur les interfaces et le flux d’appels. L’API de panier appelle le catalogue, puis le parcours Arazzo décrit les appels au panier et au paiement. Les ports et URLs se configurent avec `PORT`, `CATALOG_URL` et `CART_URL`.

OpenAPI décrit **ce qu’une API offre** : chemins, méthodes HTTP, paramètres, formats de requêtes/réponses et opérations identifiées par `operationId`. Les contrats sont la référence d’interface pour les consommateurs et les outils.

Arazzo décrit **comment atteindre un objectif avec une ou plusieurs APIs** : l’ordre des étapes, les dépendances, les valeurs transmises entre appels, les critères de succès et les sorties du parcours. Il complète OpenAPI; il ne remplace ni les contrats, ni le code des services, ni un moteur d’orchestration en production.

Arazzo Maestro rend ces descriptions vérifiables et exploitables : `lint` contrôle la structure Arazzo, les références entre étapes et la résolution des `operationId` dans les contrats OpenAPI; `view` produit une vue partageable du parcours; `test gen e2e` génère des tests Hurl et `test gen perf` des scripts k6. La génération n’exécute pas les services : il faut les démarrer et fournir les URLs d’environnement pour exécuter les tests. Le dépôt utilise les fonctionnalités documentées du CLI; vérifie la matrice de conformité de Maestro si tu étends l’exemple au-delà des éléments couverts.

## Vérifier Arazzo et générer les artefacts

Depuis la racine du dépôt :

```sh
arazzo-maestro lint workflows/shop.arazzo.yaml
arazzo-maestro view workflows/shop.arazzo.yaml -o dist --theme dark
arazzo-maestro test gen e2e workflows/shop.arazzo.yaml -o dist/
arazzo-maestro test gen perf workflows/shop.arazzo.yaml -o dist/
```

Les fichiers produits restent des artefacts générés : ils ne remplacent pas les contrats ni les sources. Pour exécuter l’E2E contre les services démarrés, utilise la commande `arazzo-maestro test run e2e` avec les options de la version installée (`--help`); les URLs sont choisies au moment de l’exécution.

## Structure

```text
cmd/                  points d’entrée des trois services
internal/api/         handlers HTTP partagés et configuration
contracts/            contrats OpenAPI 3.1
workflows/            description Arazzo
```

## Limites de la démo

Pas d’authentification, de persistance, de découverte de services, de transactions distribuées ni de traitement réel de paiement. Le panier effectue un appel HTTP au catalogue; le paiement est une simulation pédagogique. Les tests vérifient les handlers et contrats basiques localement.
