@mvp
Feature: Answered questions
  The presenter marks a question as answered and it moves below the open ones.

  Scenario: An answered question moves below the open questions
    Given a room with the question "Popular?" with 2 votes and the question "Quiet?" with 0 votes
    When the presenter marks "Popular?" as answered
    Then the room shows "Quiet?" above "Popular?"
    And "Popular?" is shown as answered

  Scenario: A participant cannot mark a question as answered
    Given a room with the question "Why Go?"
    When a participant without the room key tries to mark "Why Go?" as answered
    Then the attempt is refused
    And "Why Go?" is still open

  Scenario: The key of another room does not work
    Given two rooms, and the first one has the question "Why Go?"
    When someone with the room key of the second room tries to mark "Why Go?" as answered
    Then the attempt is refused
    And "Why Go?" is still open

  Scenario: The presenter can still mark a question after reloading the page
    # The room key is kept in the presenter's browser, so only on that device.
    Given a presenter has opened a room with the question "Why Go?"
    When the presenter reloads the page
    And the presenter marks "Why Go?" as answered
    Then "Why Go?" is shown as answered
