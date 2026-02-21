# Task Completion Checklist

After completing any code changes, run the following:

1. **Format code:**
   ```bash
   gofmt -w .
   ```

2. **Run vet:**
   ```bash
   go vet ./...
   ```

3. **Run all tests:**
   ```bash
   go test ./...
   ```

4. **Build binary:**
   ```bash
   go build -o git-backup .
   ```

5. **Verify no unintended changes:**
   ```bash
   git diff
   ```

All steps must pass before considering the task complete.
