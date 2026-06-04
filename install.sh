#!/bin/bash

echo "🚀 Installation de FrameworkGokit"

# Installer le CLI
cd frameworkgokit-cli
go build -o frameworkgokit
go install

# Retour au dossier racine
cd ..

echo ""
echo "✅ FrameworkGokit installé avec succès !"
echo ""
echo "Pour l'utiliser :"
echo "  cd ~/frameworkgokit-project"
echo "  ./frameworkgokit-cli/frameworkgokit version"
echo ""
echo "Ou ajoutez au PATH :"
echo "  export PATH=\$PATH:~/frameworkgokit-project/frameworkgokit-cli"
