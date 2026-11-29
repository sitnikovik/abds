# Local student project of lab 1 (dev/ is not committed).
LAB1_DIR = dev/student

# Brings up the student project, prepares its data and runs the lab 1 autograder against it.
.PHONY: lab1
lab1:
	@test -d $(LAB1_DIR) || { echo "❌ $(LAB1_DIR) not found: create the local student project first"; exit 1; }
	@$(MAKE) -C $(LAB1_DIR) run
	@$(MAKE) -C $(LAB1_DIR) setup
	@$(MAKE) -C $(LAB1_DIR) check

# Local student project of lab 2: the same project as lab 1 after the migration to the cluster (dev/ is not committed).
LAB2_DIR = dev/student

# Brings up the migrated student project, prepares its data, smoke-runs the producer
# and runs the lab 1 checks and the lab 2 checks of the stack sequentially.
.PHONY: lab2
lab2:
	@test -d $(LAB2_DIR) || { echo "❌ $(LAB2_DIR) not found: create the local student project first"; exit 1; }
	@$(MAKE) -C $(LAB2_DIR) run
	@$(MAKE) -C $(LAB2_DIR) setup
	@$(MAKE) -C $(LAB2_DIR) check2
