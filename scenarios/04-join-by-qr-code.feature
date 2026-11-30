@mvp
Feature: Join by QR code
  The presenter shows a QR code on the projector. Participants scan it with a
  phone and land in the room in the browser.
  # A camera cannot be tested. The tests decode the QR code image that the page
  # shows with a Go QR decoder (an approved test dependency) and open the decoded
  # address in another browser, which is what a scan does.

  Scenario: The presenter sees a QR code and the room code
    When a presenter opens a room
    Then the presenter's page shows the room code
    And decoding the QR code image on that page gives the address of that room, which contains the room code

  Scenario: Opening the address in the QR code leads into the room
    Given a presenter has opened a room with the question "Can you hear us?"
    When a participant opens the address decoded from the room's QR code image
    Then the participant sees the question "Can you hear us?"
    And the participant did not have to type the room code

  Scenario: The QR code does not give away presenter rights
    Given a presenter has opened a room
    When a participant opens the address decoded from the room's QR code image
    Then the participant does not have the room key
