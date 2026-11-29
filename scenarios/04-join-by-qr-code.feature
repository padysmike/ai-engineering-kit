@mvp
Feature: Join by QR code
  The presenter shows a QR code on the projector. Participants scan it with a
  phone and land in the room in the browser.
  # A camera cannot be tested. The tests read the content of the QR code that the
  # page shows and open it in another browser, which is what a scan does.

  Scenario: The presenter sees a QR code and the room code
    When a presenter opens a room
    Then the presenter's page shows a QR code
    And the presenter's page shows the room code

  Scenario: Opening the address in the QR code leads into the room
    Given a presenter has opened a room with the question "Can you hear us?"
    When a participant opens the address in the room's QR code
    Then the participant sees the question "Can you hear us?"
    And the participant did not have to type the room code

  Scenario: The QR code does not give away presenter rights
    Given a presenter has opened a room
    When a participant opens the address in the room's QR code
    Then the participant does not have the room key
