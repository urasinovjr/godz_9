package service

import (
	"context"
	"errors"
	"ledger/internal/domain"
	"testing"
	"time"
)

type memBudgetRepo struct {
	items map[string]domain.Budget
}

func newMemBudgetRepo() *memBudgetRepo {
	return &memBudgetRepo{items: map[string]domain.Budget{}}
}

func (r *memBudgetRepo) Upsert(ctx context.Context, b domain.Budget) error {
	r.items[b.Category] = b
	return nil
}

func (r *memBudgetRepo) GetByCategory(ctx context.Context, category string) (domain.Budget, bool, error) {
	b, ok := r.items[category]
	return b, ok, nil
}

func (r *memBudgetRepo) List(ctx context.Context) ([]domain.Budget, error) {
	result := []domain.Budget{}
	for _, b := range r.items {
		result = append(result, b)
	}
	return result, nil
}

type memExpenseRepo struct {
	items []domain.Transaction
	delay time.Duration
}

func (r *memExpenseRepo) Create(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	tx.ID = len(r.items) + 1
	r.items = append(r.items, tx)
	return tx, nil
}

func (r *memExpenseRepo) List(ctx context.Context) ([]domain.Transaction, error) {
	result := make([]domain.Transaction, len(r.items))
	copy(result, r.items)
	return result, nil
}

func (r *memExpenseRepo) SumByCategory(ctx context.Context, category string) (float64, error) {
	spent := 0.0
	for _, t := range r.items {
		if t.Category == category {
			spent = spent + t.Amount
		}
	}
	return spent, nil
}

func (r *memExpenseRepo) ListCategories(ctx context.Context, from, to string) ([]string, error) {
	if r.delay > 0 {
		select {
		case <-time.After(r.delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	seen := map[string]bool{}
	categories := []string{}
	for _, t := range r.items {
		if t.Date >= from && t.Date <= to && !seen[t.Category] {
			seen[t.Category] = true
			categories = append(categories, t.Category)
		}
	}
	return categories, nil
}

func (r *memExpenseRepo) SumByCategoryPeriod(ctx context.Context, category, from, to string) (float64, error) {
	if r.delay > 0 {
		select {
		case <-time.After(r.delay):
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}

	sum := 0.0
	for _, t := range r.items {
		if t.Category == category && t.Date >= from && t.Date <= to {
			sum = sum + t.Amount
		}
	}
	return sum, nil
}

func TestAddTransactionBudget(t *testing.T) {
	ctx := context.Background()
	svc := New(newMemBudgetRepo(), &memExpenseRepo{}, nil)

	err := svc.SetBudget(ctx, domain.Budget{Category: "еда", Limit: 5000})
	if err != nil {
		t.Fatalf("не получилось поставить бюджет: %v", err)
	}

	t.Run("within_limit", func(t *testing.T) {
		tx, err := svc.AddTransaction(ctx, domain.Transaction{Amount: 3000, Category: "еда", Date: "2026-11-01"})
		if err != nil {
			t.Errorf("ошибки быть не должно, получили: %v", err)
		}
		if tx.ID == 0 {
			t.Errorf("у добавленной транзакции должен появиться id")
		}
		list, _ := svc.ListTransactions(ctx)
		if len(list) != 1 {
			t.Errorf("должна быть 1 транзакция, а их %d", len(list))
		}
	})

	t.Run("exceeded", func(t *testing.T) {
		_, err := svc.AddTransaction(ctx, domain.Transaction{Amount: 2500, Category: "еда", Date: "2026-11-02"})
		if err != domain.ErrBudgetExceeded {
			t.Errorf("ожидалась ошибка budget exceeded, получили: %v", err)
		}
		list, _ := svc.ListTransactions(ctx)
		if len(list) != 1 {
			t.Errorf("транзакция не должна была добавиться, а их %d", len(list))
		}
	})
}

func TestGetReportSummary(t *testing.T) {
	ctx := context.Background()
	svc := New(newMemBudgetRepo(), &memExpenseRepo{}, nil)

	svc.AddTransaction(ctx, domain.Transaction{Amount: 400, Category: "еда", Date: "2026-11-05"})
	svc.AddTransaction(ctx, domain.Transaction{Amount: 250, Category: "транспорт", Date: "2026-11-10"})
	svc.AddTransaction(ctx, domain.Transaction{Amount: 1000, Category: "еда", Date: "2026-10-01"})

	report, err := svc.GetReportSummary(ctx, "2026-11-01", "2026-11-30")
	if err != nil {
		t.Fatalf("не получилось построить отчет: %v", err)
	}
	if report.Total != 650 {
		t.Errorf("ожидалась сумма 650, получили %.2f", report.Total)
	}
	if report.ByCategory["еда"] != 400 || report.ByCategory["транспорт"] != 250 {
		t.Errorf("неправильные суммы по категориям: %v", report.ByCategory)
	}
}

func TestGetReportSummaryTimeout(t *testing.T) {
	repo := &memExpenseRepo{
		delay: 300 * time.Millisecond,
		items: []domain.Transaction{
			{ID: 1, Amount: 400, Category: "еда", Date: "2026-11-05"},
			{ID: 2, Amount: 250, Category: "транспорт", Date: "2026-11-10"},
		},
	}
	svc := New(newMemBudgetRepo(), repo, nil)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := svc.GetReportSummary(ctx, "2026-11-01", "2026-11-30")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("ожидалась ошибка context.DeadlineExceeded, получили: %v", err)
	}
}
