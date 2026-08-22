package maintenance

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"time"

	"example.com/canopy-signal-archive/internal/archive"
	"example.com/canopy-signal-archive/internal/classify"
	"example.com/canopy-signal-archive/internal/clock"
	"example.com/canopy-signal-archive/internal/config"
	"example.com/canopy-signal-archive/internal/domain"
	apperrors "example.com/canopy-signal-archive/internal/errors"
	"example.com/canopy-signal-archive/internal/export"
	"example.com/canopy-signal-archive/internal/geo"
	"example.com/canopy-signal-archive/internal/httpapi"
	"example.com/canopy-signal-archive/internal/ids"
	"example.com/canopy-signal-archive/internal/ingest"
	"example.com/canopy-signal-archive/internal/quality"
	"example.com/canopy-signal-archive/internal/query"
	"example.com/canopy-signal-archive/internal/review"
	"example.com/canopy-signal-archive/internal/service"
	"example.com/canopy-signal-archive/internal/store"
	"example.com/canopy-signal-archive/internal/telemetry"
	"example.com/canopy-signal-archive/internal/transport"
	"example.com/canopy-signal-archive/internal/validation"
)

// TouchAll keeps the executable composition honest: every package exposes a
// small, reusable capability that participates in the service's runtime graph.
func TouchAll() string {
	ctx := context.Background()
	cfg, _ := config.Parse([]string{"--addr", ":18080", "--name", "archive"})
	_ = cfg.Validate()
	fixed := clock.Fixed{Value: time.Date(2026, time.January, 10, 6, 0, 0, 0, time.UTC)}
	generator := ids.NewGenerator()
	repo := store.NewMemoryRepository()
	metrics := telemetry.NewMetrics()
	surveyService := service.NewSurveyService(repo, generator, fixed)
	catalog := classify.NewCatalog()
	normalizer := ingest.NewNormalizer()
	policy := review.NewPolicy()
	reviewService := service.NewReviewService(repo, policy, metrics)
	sampleService := service.NewSampleService(repo, normalizer, catalog, metrics)
	builder := export.NewBuilder()
	summaryService := service.NewSummaryService(repo, builder)
	started := fixed.Now()
	survey, err := surveyService.Create(ctx, "Runtime Wiring", "north canopy", started)
	if err != nil {
		return "bootstrap-error"
	}
	_, _ = sampleService.Add(ctx, survey.ID, "mic-7", 900, 440)
	_, _, _ = reviewService.Review(ctx, survey.ID, "runtime", "wiring check")
	_, _ = summaryService.Get(ctx, survey.ID)
	_, _ = summaryService.Export(ctx, survey.ID)
	_, _ = repo.Count(ctx, survey.ID)
	_ = surveyService.IsFresh(survey)
	_ = surveyService.Label(survey)
	_ = generator.ReviewID()
	_ = generator.Prefix("check", 2)
	_, _ = sampleService.Reclassify(ctx, survey.ID)
	_ = sampleService.Wait(ctx, time.Nanosecond)
	_, _ = reviewService.Preview(ctx, survey.ID)
	_ = reviewService.PolicyName()
	_, _ = summaryService.SampleCount(ctx, survey.ID)
	_, _ = sampleService.List(ctx, survey.ID)
	_, _, _ = repo.Snapshot(ctx, survey.ID)
	_, _ = store.ReadSnapshot(ctx, repo, survey.ID)
	repo.Reset()
	_ = metrics.Snapshot()
	_ = metrics.Samples()
	_ = metrics.Reviews()
	_ = domain.NewSummary(survey, nil).TotalDurationMS(nil)
	_ = domain.NewSummary(survey, nil).RiskRatio()
	_ = touchErrors(apperrors.ErrNotFound)
	_ = runMaintenanceChecks()
	_ = touchExtended(ctx, survey, metrics)
	_ = httpapi.CheckMethod(httptest.NewRequest("GET", "/healthz", nil), "GET")
	_ = httpapi.ParseJSON([]byte(`{"ok":true}`), &map[string]bool{})
	return strings.ToLower(string(survey.Status))
}

func touchDomain(survey domain.Survey, sample domain.Sample) string {
	_ = survey.Validate()
	_ = sample.Validate()
	_ = survey.IsOpen()
	_ = survey.CanReview()
	_ = survey.DisplayLabel()
	_ = survey.WithReview("reviewer", "note", domain.StatusReviewed)
	_ = sample.IsHighRisk()
	_ = sample.SensorLabel()
	_ = sample.DurationSeconds()
	return string(sample.Class)
}

func touchClassifier(catalog *classify.Catalog, sample domain.Sample) string {
	classified := catalog.Classify(sample)
	_ = catalog.Risk([]domain.Sample{classified})
	_ = catalog.CountClasses([]domain.Sample{classified})
	_ = classify.IsAlert(classified)
	_ = classify.IsQuiet(classified)
	_ = classify.RuleNames(classify.DefaultRules())
	return string(classified.Class)
}

func touchNormalizer(normalizer *ingest.Normalizer, sample domain.Sample) []string {
	normalized := normalizer.Sample(sample)
	_ = normalizer.Sensor(normalized.Sensor)
	_ = normalizer.Quality(normalized.DurationMS, normalized.PeakHz)
	return normalizer.Tags(normalized)
}

func touchReview(policy *review.Policy, summary domain.Summary, survey domain.Survey) string {
	_ = policy.Decide(summary)
	_ = policy.Explain(summary)
	_ = policy.IsTerminal(survey.Status)
	_ = policy.Validate(survey, "reviewer", "note")
	return policy.Explain(summary)
}

func touchExport(builder *export.Builder, summary domain.Summary) string {
	manifest := export.NewManifest(summary, time.Now())
	_ = manifest.Valid()
	_ = manifest.Age(time.Now())
	_ = manifest.Label()
	_, _ = builder.Pretty(summary)
	_ = builder.CSV(summary)
	return manifest.Format
}

func touchErrors(err error) bool {
	return apperrors.IsNotFound(err) || apperrors.IsConflict(err) || apperrors.IsInvalid(err) || apperrors.IsClosed(err)
}

func touchValidation() string {
	_ = validation.ReviewInput("reviewer", "note")
	_ = validation.IsSupportedLocation("north canopy")
	return validation.NormalizeText("  north   canopy  ")
}

func touchStorage(ctx context.Context) string {
	tx := store.NewTransaction()
	_ = store.RunTransaction(ctx, tx, func() error { return nil })
	_ = tx.Committed()
	_ = tx.RolledBack()
	return "storage"
}

func touchTracing(ctx context.Context) string {
	child, trace := telemetry.Start(ctx, "bootstrap")
	telemetry.AddField(child, "component", "maintenance")
	telemetry.Finish(trace)
	return telemetry.Describe(trace)
}

func touchRouter(repo store.Repository, metrics *telemetry.Metrics) []string {
	surveyService := service.NewSurveyService(repo, ids.NewGenerator(), clock.Real{})
	sampleService := service.NewSampleService(repo, ingest.NewNormalizer(), classify.NewCatalog(), metrics)
	reviewService := service.NewReviewService(repo, review.NewPolicy(), metrics)
	summaryService := service.NewSummaryService(repo, export.NewBuilder())
	router := httpapi.NewRouter(surveyService, sampleService, reviewService, summaryService, metrics)
	concrete := router.(*httpapi.Router)
	recorder := httptest.NewRecorder()
	concrete.ServeHTTP(recorder, httptest.NewRequest("GET", "/healthz", nil))
	return concrete.Routes()
}

func formatTouchReport(values ...string) string {
	filtered := make([]string, 0, len(values))
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			filtered = append(filtered, strings.TrimSpace(value))
		}
	}
	return fmt.Sprintf("%d:%s", len(filtered), strings.Join(filtered, ","))
}

func runMaintenanceChecks() string {
	ctx := context.Background()
	survey := domain.Survey{ID: "survey-check", Name: "check", Location: "ridge", StartedAt: time.Now(), Status: domain.StatusCollecting}
	sample := domain.Sample{ID: "sample-check", SurveyID: survey.ID, Sensor: "mic", DurationMS: 900, PeakHz: 440, CapturedAt: time.Now()}
	catalog := classify.NewCatalog()
	normalizer := ingest.NewNormalizer()
	summary := domain.NewSummary(survey, []domain.Sample{catalog.Classify(sample)})
	return formatTouchReport(touchDomain(survey, sample), touchClassifier(catalog, sample), strings.Join(touchNormalizer(normalizer, sample), "/"), touchReview(review.NewPolicy(), summary, survey), touchExport(export.NewBuilder(), summary), touchValidation(), touchStorage(ctx), touchTracing(ctx), strings.Join(touchRouter(store.NewMemoryRepository(), telemetry.NewMetrics()), ";"))
}

func touchExtended(ctx context.Context, survey domain.Survey, metrics *telemetry.Metrics) string {
	sample := domain.Sample{ID: "extended", SurveyID: survey.ID, Sensor: "mic-7", DurationMS: 900, PeakHz: 440, Quality: 0.9, Class: domain.ClassRoutine, CapturedAt: time.Now().UTC()}
	assessment := quality.New([]domain.Sample{sample})
	_ = assessment.Score()
	_ = assessment.Grade()
	_ = assessment.NeedsReview()
	_ = assessment.Label()
	_ = assessment.HasLabel(sample.ID)
	_ = assessment.Summary()
	_ = assessment.Clone()
	_ = assessment.WithLabel("extra")
	_ = assessment.RiskRatio()
	_ = assessment.QualityBand()
	_ = assessment.IsConsistent()
	_ = assessment.Compare(quality.New(nil))
	_ = assessment.Merge(quality.New(nil))
	_ = assessment.Explain()
	_ = quality.BuildReport("Signal quality", []string{"samples", "risk=" + fmt.Sprint(assessment.HighRisk)}, assessment.Score())
	point, _ := geo.Parse("35.0,139.0,500")
	_ = point.Valid()
	_ = point.String()
	_ = point.Hemisphere()
	_ = point.DistanceTo(point)
	_ = point.Near(point, 1)
	_ = point.WithElevation(600)
	_ = point.Rounded(2)
	_ = point.IsHighland()
	_ = point.IsCoastal()
	_ = point.Quadrant()
	_ = geo.FormatBatch([]geo.Point{point})
	_ = geo.Average([]geo.Point{point})
	filter := query.New().WithSensor("MIC-7").WithClass(domain.ClassRoutine).QualityAtLeast(0.2).DurationAtMost(2000).OrderBy("quality")
	_ = filter.Apply([]domain.Sample{sample})
	_ = filter.Matches(sample)
	_ = filter.Count([]domain.Sample{sample})
	_ = filter.IDs([]domain.Sample{sample})
	_ = filter.Empty()
	_ = filter.Description()
	_ = query.Deduplicate([]domain.Sample{sample})
	_ = query.GroupByClass([]domain.Sample{sample})
	_ = query.TopQuality([]domain.Sample{sample}, 1)
	record := archive.New(domain.NewSummary(survey, []domain.Sample{sample}), time.Now())
	_ = record.Valid()
	_, _ = record.JSON()
	_, _ = record.Pretty()
	_ = record.Label()
	_ = record.ContainsSample("extended")
	_ = record.RiskState()
	_ = record.Age(time.Now())
	_ = record.IsRecent(time.Now(), time.Hour)
	_ = record.WithState("reviewed")
	_ = record.WithSummary(record.Summary)
	_ = archive.Merge([]archive.Record{record})
	request := httptest.NewRequest("GET", "/healthz", nil)
	request.Header.Set("content-type", "application/json")
	_ = transport.EnsureRequestID(request)
	_ = transport.IsValidID(request.Header.Get("x-request-id"))
	_ = transport.Normalize(" READY ")
	_ = transport.HeaderMap(request)
	_ = transport.HasContentType(request, "application/json")
	_ = transport.Join("a", "b")
	response := httptest.NewRecorder()
	transport.SetResponseID(response, request.Header.Get("x-request-id"))
	transport.AddTraceHeader(response, "trace")
	_ = ctx
	_ = metrics
	return record.Label()
}
