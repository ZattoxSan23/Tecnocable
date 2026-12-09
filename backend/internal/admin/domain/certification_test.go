package domain

import "testing"

func TestCertifyMarkerAutoCertifiesStrongSeriesEvidence(t *testing.T) {
	certification := CertifyMarker(MarkerCertificationEvidence{
		ContentType:              MarkerContentSeries,
		Kind:                     DetectionCredits,
		StartMillis:              2_844_038,
		ExistenceConfidence:      .9996,
		BoundaryConfidence:       .995,
		StrongIndependentSignals: 3,
		IndependentVerifier:      VerificationPass,
		NarrativeEnd:             VerificationPass,
		PostCreditsScan:          VerificationPass,
		CrossEpisodeScore:        .98,
		CrossEpisodeVerified:     true,
	})

	if certification.Status != CertificationAutoCertified || !certification.PlaybackEligible() {
		t.Fatalf("certification=%+v", certification)
	}
}

func TestCertifyMarkerFailsSafeWhenBoundaryIsUncertain(t *testing.T) {
	certification := CertifyMarker(MarkerCertificationEvidence{
		ContentType:              MarkerContentMovie,
		Kind:                     DetectionCredits,
		StartMillis:              2_844_038,
		ExistenceConfidence:      .9999,
		BoundaryConfidence:       .994,
		StrongIndependentSignals: 4,
		IndependentVerifier:      VerificationPass,
		NarrativeEnd:             VerificationPass,
		PostCreditsScan:          VerificationPass,
	})

	if certification.Status != CertificationAutoReview || certification.PlaybackEligible() {
		t.Fatalf("certification=%+v", certification)
	}
}

func TestLockedCertificationCannotBeReplacedAutomatically(t *testing.T) {
	locked := MarkerCertification{Status: CertificationHumanCertified, Locked: true}
	if locked.CanBeReplacedAutomatically() {
		t.Fatal("locked human decision must be immutable to automatic analysis")
	}
}

func TestHumanCertificationLocksPlaybackMarker(t *testing.T) {
	certification := ConfirmMarkerForPlayback()
	if certification.Status != CertificationHumanCertified || !certification.Locked || !certification.PlaybackEligible() || certification.CanBeReplacedAutomatically() {
		t.Fatalf("human certification=%+v", certification)
	}
}

func TestRejectedMarkerNeverReachesPlayback(t *testing.T) {
	certification := RejectMarkerForPlayback()
	if certification.Status != CertificationRejected || certification.Locked || certification.PlaybackEligible() {
		t.Fatalf("rejected certification=%+v", certification)
	}
}
