# Autoriser les recettes une fois par projet

Les empreintes de la 0.2.0 imposent de réexaminer des changements parfois sans rapport avec la commande demandée. La 0.3.0 les remplace par un choix local et révocable pour tout le projet. Un refus laisse disponibles les opérations Git et la coordination des agents.

L’autorisation couvre les recettes futures et celles des branches liées. Du code introduit par une contribution externe pourra donc être exécuté sans nouvelle demande. La CLI et le tableau de bord expliquent cette portée avant accord. L’agent ne peut pas se donner cette autorisation.

Une approbation 0.2.0 limitée à une empreinte ne vaut pas consentement à cette extension. Après migration, demander l’accord au premier besoin d’exécution.
