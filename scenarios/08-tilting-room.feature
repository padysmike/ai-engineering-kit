@mvp
Feature: The room tilts at 67 questions
  Once a room holds 67 questions, the question list tilts left and right on every device.
  People who asked their system to reduce motion see a still list.

  Scenario: The list stays still at 66 questions
    Given a room with 66 questions
    When a participant opens the room
    Then the question list does not tilt

  Scenario: The 67th question makes the list tilt for everybody
    Given a room with 66 questions
    And Alice and Bob have the room open
    When Alice asks "Question number 67"
    Then within 2 seconds the question list tilts for Alice and for Bob

  Scenario: Reduced motion keeps the list still
    Given a room with 67 questions
    When a participant who prefers reduced motion opens the room
    Then the question list does not tilt
