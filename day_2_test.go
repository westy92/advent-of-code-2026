package main

import "testing"

func TestDay2Part1Example1(t *testing.T) { checkDayPart(t, 2, 1, "roygbv", 11) }
func TestDay2Part1Example2(t *testing.T) { checkDayPart(t, 2, 1, "vbgyor", 30) }
func TestDay2Part1Example3(t *testing.T) { checkDayPart(t, 2, 1, "vvvvvv", 35) }

func TestDay2Part2Example1(t *testing.T) { checkDayPart(t, 2, 2, "rybryb", 32) }
func TestDay2Part2Example2(t *testing.T) { checkDayPart(t, 2, 2, "vrvbvg", 33) }
func TestDay2Part2Example3(t *testing.T) { checkDayPart(t, 2, 2, "groovyyoyo", 55) }
func TestDay2Part2Example4(t *testing.T) { checkDayPart(t, 2, 2, "roygbvroygbvroygbv", 103) }
