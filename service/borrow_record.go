package service
import(
	"time"
	"library/model"
	"library/repository"
)
type BorrowRequest struct {
    BookID uint `json:"book_id"`
}

type ReturnRequest struct {
    RecordID uint `json:"record_id"`
}
const BorrowDays = 30

func BorrowBook(userID uint, bookID uint) (model.BorrowRecord, error) {

    now := time.Now()

    record := model.BorrowRecord{
        UserID:   userID,
        BookID:   bookID,
        BorrowAt: now,
        DueAt:    now.AddDate(0, 0, BorrowDays),
        ReturnAt: nil,
    }

    err := repository.BorrowBook(&record)

    if err != nil {
        return model.BorrowRecord{}, err
    }

    return record, nil
}

func ReturnBook(userID uint, recordID uint) error {

    err := repository.ReturnBook(userID, recordID)

    if err != nil {
        return err
    }

    return nil
}

func IsOverdue(record model.BorrowRecord) bool {
    if record.ReturnAt == nil {
        return time.Now().After(record.DueAt)
    }

    return record.ReturnAt.After(record.DueAt)
}

func GetCurrentBorrows(userID uint) ([]model.BorrowRecord, error) {
    records, err := repository.GetCurrentBorrows(userID)

    if err != nil {
        return nil, err
    }

    for i := range records {
        records[i].IsOverdue = IsOverdue(records[i])
    }

    return records, nil
}

func GetHistoryBorrows(userID uint) ([]model.BorrowRecord, error) {
    records, err := repository.GetHistoryBorrows(userID)

    if err != nil {
        return nil, err
    }

    for i := range records {
        records[i].IsOverdue = IsOverdue(records[i])
    }

    return records, nil
}