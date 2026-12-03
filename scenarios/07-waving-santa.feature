@mvp
Feature: Waving Santa
  When a participant upvotes, a Santa appears on their screen and waves.
  When a participant sends a question, Santa gestures and makes a sound, unless sound is muted.
  # Sound is checked through the page's own record of what it played, because a headless browser has no speakers.

  Scenario: Santa waves after an upvote
    Given a participant is in a room with the question "Wave for me"
    When the participant upvotes "Wave for me"
    Then the participant sees Santa waving

  Scenario: Santa gestures and makes a sound after a question
    Given a participant is in a room
    When the participant asks "Is Santa real?"
    Then the participant sees Santa gesturing
    And the participant's page plays Santa's sound

  Scenario: A muted page shows Santa without sound
    Given a participant is in a room
    And the participant has muted the sound
    When the participant asks "Quiet please?"
    Then the participant sees Santa gesturing
    And the participant's page plays no sound
