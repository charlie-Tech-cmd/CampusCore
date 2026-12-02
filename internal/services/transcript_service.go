package services

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"campuscore/internal/academic"
	"campuscore/internal/models"
)

type transcriptCourseRepository interface {
	FindByCodes(institutionID int64, codes []string) ([]models.Course, error)
}

// TranscriptService generates student transcripts.
type TranscriptService struct {
	users       models.UserRepository
	courses     transcriptCourseRepository
	results     models.ResultRepository
	departments models.DepartmentRepository
	faculties   models.FacultyRepository
}

// NewTranscriptService creates a transcript service.
func NewTranscriptService(
	users models.UserRepository,
	courses transcriptCourseRepository,
	results models.ResultRepository,
	departments models.DepartmentRepository,
	faculties models.FacultyRepository,
) *TranscriptService {
	return &TranscriptService{
		users:       users,
		courses:     courses,
		results:     results,
		departments: departments,
		faculties:   faculties,
	}
}

// GenerateTranscript generates a complete transcript for a student.
func (s *TranscriptService) GenerateTranscript(
	institutionID int64,
	studentID string,
) (*models.Transcript, error) {

	// Verify student exists.
	student, err := s.users.FindByID(institutionID, studentID)
	if err != nil {
		return nil, err
	}

	// Resolve department and faculty information.
	var departmentName string
	var facultyName string

	if student.DepartmentID > 0 {
		department, err := s.departments.FindByID(institutionID, student.DepartmentID)
		if err != nil {
			return nil, err
		}

		departmentName = department.Name

		faculty, err := s.faculties.FindByID(institutionID, department.FacultyID)
		if err != nil {
			return nil, err
		}

		facultyName = faculty.Name
	}

	// Retrieve student's results.
	results, err := s.results.FindByStudent(institutionID, studentID)
	if err != nil {
		return nil, err
	}

	// Student must have at least one result.
	if len(results) == 0 {
		return nil, errors.New("no academic results found")
	}

	var (
		totalQualityPoints float64
		totalCreditUnits   int
	)

	for _, result := range results {
		totalQualityPoints += academic.CalculateQualityPoints(
			result.GradePoint,
			result.CreditUnits,
		)

		totalCreditUnits += result.CreditUnits
	}

	cgpa := academic.CalculateGPA(
		totalQualityPoints,
		totalCreditUnits,
	)

	classification := academic.ClassifyDegree(cgpa)

	// Build semester transcript.
	semesters, err := s.buildSemesterTranscripts(institutionID, results)
	if err != nil {
		return nil, err
	}

	transcript := &models.Transcript{
		StudentID: student.ID,

		StudentName: strings.TrimSpace(
			student.Surname + " " +
				student.FirstName + " " +
				student.MiddleName,
		),

		MatricNumber: student.ID,

		DepartmentName: departmentName,
		FacultyName:    facultyName,

		CGPA:           cgpa,
		Classification: classification,

		Semesters:   semesters,
		GeneratedAt: time.Now(),
	}

	return transcript, nil
}

// buildSemesterTranscripts groups results into semester transcripts.
func (s *TranscriptService) buildSemesterTranscripts(
	institutionID int64,
	results []models.Result,
) ([]models.SemesterTranscript, error) {

	courseCodes := make([]string, 0, len(results))
	seenCourseCodes := make(map[string]struct{}, len(results))
	for _, result := range results {
		if _, seen := seenCourseCodes[result.CourseCode]; seen {
			continue
		}
		seenCourseCodes[result.CourseCode] = struct{}{}
		courseCodes = append(courseCodes, result.CourseCode)
	}

	courses, err := s.courses.FindByCodes(institutionID, courseCodes)
	if err != nil {
		return nil, fmt.Errorf("failed to find transcript courses: %w", err)
	}
	coursesByCode := make(map[string]models.Course, len(courses))
	for _, course := range courses {
		coursesByCode[course.Code] = course
	}

	semesterMap := make(map[string]*models.SemesterTranscript)

	for _, result := range results {
		course, exists := coursesByCode[result.CourseCode]
		if !exists {
			return nil, fmt.Errorf(
				"failed to find course %s: course not found",
				result.CourseCode,
			)
		}

		key := result.Session + "-" +
			result.Semester + "-" +
			strconv.Itoa(course.Level)

		semester, exists := semesterMap[key]
		if !exists {
			semester = &models.SemesterTranscript{
				Session:  result.Session,
				Semester: result.Semester,
				Level:    course.Level,
			}

			semesterMap[key] = semester
		}

		entry := models.TranscriptEntry{
			CourseCode:  result.CourseCode,
			CourseTitle: course.Title,
			CreditUnits: result.CreditUnits,
			Score:       result.Score,
			Grade:       result.Grade,
			GradePoint:  result.GradePoint,
			Session:     result.Session,
			Semester:    result.Semester,
			Level:       course.Level,
		}

		semester.Courses = append(
			semester.Courses,
			entry,
		)

		semester.TotalUnits += result.CreditUnits

		semester.QualityPoints += academic.CalculateQualityPoints(
			result.GradePoint,
			result.CreditUnits,
		)
	}

	var semesters []models.SemesterTranscript

	for _, semester := range semesterMap {
		semester.GPA = academic.CalculateGPA(
			semester.QualityPoints,
			semester.TotalUnits,
		)

		semesters = append(
			semesters,
			*semester,
		)
	}

	// Ensure transcript semesters have deterministic ordering.
	sort.Slice(semesters, func(i, j int) bool {
		if semesters[i].Level != semesters[j].Level {
			return semesters[i].Level < semesters[j].Level
		}

		if semesters[i].Session != semesters[j].Session {
			return semesters[i].Session < semesters[j].Session
		}

		return semesters[i].Semester < semesters[j].Semester
	})

	return semesters, nil
}
