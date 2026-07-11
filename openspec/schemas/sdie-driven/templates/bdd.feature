Feature: Describe the user-visible capability

  Background:
    Given shared preconditions when needed

  Scenario: Happy path
    Given a meaningful initial state
    When the user performs an action
    Then the observable result is shown

  Scenario: Boundary or empty state
    Given a meaningful boundary condition
    When the user performs the same action
    Then the observable boundary behavior is shown
