@mvp
Feature: Works on a phone and on a desktop
  The same page works on a phone 360 pixels wide and on a desktop screen 1280 pixels wide.

  Scenario: A participant asks and upvotes on a phone
    Given a participant is in a room on a screen 360 pixels wide
    When the participant asks "Asked from a phone"
    And the participant upvotes "Asked from a phone"
    Then the participant sees "Asked from a phone" with 1 upvote
    And the page does not scroll sideways

  Scenario: A participant asks and upvotes on a desktop
    Given a participant is in a room on a screen 1280 pixels wide
    When the participant asks "Asked from a desktop"
    And the participant upvotes "Asked from a desktop"
    Then the participant sees "Asked from a desktop" with 1 upvote
    And the page does not scroll sideways
