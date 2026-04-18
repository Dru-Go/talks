// In TestMain
container.Snapshot(ctx, postgres.WithSnapshotName("clean"))

// In each test
t.Cleanup(func() { container.Restore(...) })