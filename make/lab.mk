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

# Local student project of lab 3: the same project as lab 2 with Airflow and the billing dag added (dev/ is not committed).
LAB3_DIR = dev/student

# Brings up the orchestrated student project, prepares its data, smoke-runs the producer
# and runs the lab 1, lab 2 and lab 3 checks of the stack sequentially.
.PHONY: lab3
lab3:
	@test -d $(LAB3_DIR) || { echo "❌ $(LAB3_DIR) not found: create the local student project first"; exit 1; }
	@$(MAKE) -C $(LAB3_DIR) run
	@$(MAKE) -C $(LAB3_DIR) setup
	@$(MAKE) -C $(LAB3_DIR) check3

# Local reference implementation of the term work "Log collection system" (dev/ is not committed).
TERM_DIR = dev/term

# Brings up the term work reference, prepares its data and runs the term work autograder against it.
.PHONY: termlogging
termlogging:
	@test -d $(TERM_DIR) || { echo "❌ $(TERM_DIR) not found: create the local term work reference first"; exit 1; }
	@$(MAKE) -C $(TERM_DIR) run
	@$(MAKE) -C $(TERM_DIR) setup
	@$(MAKE) -C $(TERM_DIR) checkterm
