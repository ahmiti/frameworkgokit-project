#!/bin/bash

echo "🎯 Création d'un service de démonstration..."

# Créer un service
./frameworkgokit-cli/frameworkgokit new api demo-service --org github.com/demo
cd demo-service

# Ajouter des composants
../frameworkgokit-cli/frameworkgokit add domain User
../frameworkgokit-cli/frameworkgokit add domain Product
../frameworkgokit-cli/frameworkgokit add usecase CreateUser
../frameworkgokit-cli/frameworkgokit add usecase CreateProduct
../frameworkgokit-cli/frameworkgokit add repo user --driver postgres
../frameworkgokit-cli/frameworkgokit add handler user --resource users

echo ""
echo "✅ Service démo créé dans ./demo-service"
echo "Pour le lancer :"
echo "  cd demo-service"
echo "  go mod tidy"
echo "  go run cmd/server/main.go"
