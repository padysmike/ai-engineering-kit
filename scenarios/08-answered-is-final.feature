@mvp
Feature: The answered mark is final
  An answered question takes no more votes or reactions, and it stays answered.

  Scenario: An answered question cannot be upvoted
    Given a room with the question "Why Go?" that has 1 vote and is marked as answered
    When a participant who has not voted for it tries to upvote "Why Go?"
    Then the attempt is refused because the question is answered
    And "Why Go?" has 1 vote

  Scenario: An answered question cannot be reacted to
    Given a room with the question "Why Go?" that is marked as answered
    When a participant tries to react to "Why Go?" with 👍
    Then the attempt is refused because the question is answered
    And "Why Go?" has no reactions

  Scenario: The answered mark cannot be undone
    Given a room with the question "Why Go?" that is marked as answered
    When the presenter loads the room
    Then the presenter's page offers no way to mark "Why Go?" as open again
    When the presenter sends the request that marks "Why Go?" as answered once more
    Then "Why Go?" is still shown as answered
