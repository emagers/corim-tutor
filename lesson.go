package main

// Lesson describes a single unit of the curriculum.
type Lesson struct {
	ID        string
	Title     string
	Concept   string            // long-form teaching text
	Exercise  string            // instructions for the learner
	Companion string            // optional path to a longer-form companion .md
	Scaffold  map[string]string // filename -> starter content
	Check     func(path string) CheckResult
}

type Finding struct {
	Ok  bool
	Msg string
}

type CheckResult struct {
	Pass     bool
	Findings []Finding
	Hints    []string
}

// Lessons returns the full ordered curriculum.
func Lessons() []Lesson {
	return []Lesson{
		lessonRATS(),
		lessonCBORCOSE(),
		lessonComidSkeleton(),
		lessonClassInstance(),
		lessonReferenceTriple(),
		lessonEndorsementTriple(),
		lessonAttestKeyTriple(),
		lessonDevIdentityTriple(),
		lessonCoswid(),
		lessonCorimWrapper(),
		lessonCoseSign(),
		lessonProfiles(),
		lessonCapstone(),
	}
}
