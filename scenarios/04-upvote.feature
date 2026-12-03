@poc
Feature: Upvote a question
  A participant upvotes the questions they want answered first, once per question.
  The list is ordered by upvotes, most first; ties are ordered oldest first.

  Scenario: An upvote moves a question up
    Given a room with the questions "Older question" and "Newer question" with 0 upvotes each
    When a participant upvotes "Newer question"
    Then the room lists "Newer question" with 1 upvote first and "Older question" with 0 upvotes second

  Scenario: A participant cannot upvote the same question twice
    Given a room with the question "Only question"
    And a participant has upvoted "Only question"
    When the participant upvotes "Only question" again
    Then the participant sees the message "You have already upvoted this question"
    And the room lists "Only question" with 1 upvote

  Scenario: Upvotes from different participants add up live
    Given Alice and Bob are in a room with the question "Popular question"
    And Carol has the room open
    When Alice upvotes "Popular question"
    And Bob upvotes "Popular question"
    Then within 2 seconds Carol sees "Popular question" with 2 upvotes
