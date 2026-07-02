.PHONY: all build extract run clean

all: build extract run

build:
	@echo "🛠️  Rebuilding the Docker image..."
	docker build -t ssh-portfolio-builder -f ssh-shell/Dockerfile ssh-shell/

extract:
	@echo "📦  Extracting the fresh binary..."
	@# Remove existing temp-container if it got left behind in a previous run
	-@docker rm -f temp-container 2>/dev/null || true
	docker create --name temp-container ssh-portfolio-builder
	docker cp temp-container:/ssh-portfolio ./ssh-shell/ssh-portfolio
	docker rm temp-container

run:
	@echo "🚀  Rerunning and testing!"
	./ssh-shell/ssh-portfolio

clean:
	@echo "🧹  Cleaning up temp containers..."
	-@docker rm -f temp-container 2>/dev/null || true
