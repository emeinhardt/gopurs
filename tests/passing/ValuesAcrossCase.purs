-- @inline export word never
-- @inline export chooseWithFallback never
-- @inline export expect never
-- @inline export errors never
-- @inline export statusText always
-- @inline export validateJob never
-- @inline export validateJobNamed never
-- @inline export collectJobErrors never
module Main where

-- @dependencies: assert effect either prelude

import Prelude
import Data.Either (Either(..))
import Effect (Effect)
import Test.Assert (assert)

data Token = A | B | C | Word Int String

word :: String -> Token
word s = Word 0 s

chooseWithFallback :: Token -> String -> Token
chooseWithFallback token s =
  let fallback = word s
  in case token of
    A -> A
    B -> B
    C -> C
    _ -> fallback

-- The checks below model a sequence of assertions: a job should have some
-- expected name and status.
data Status = Queued | Running | Finished | Failed String

-- Three named alternatives provide the switch-shaped control flow.
-- Inlining this helper puts that control flow inside each checking function.
statusText :: Status -> String
statusText = case _ of
  Queued -> "queued"
  Running -> "running"
  Finished -> "finished"
  Failed reason -> reason

-- Keeping these helpers as calls preserves their returned values for
-- optimization to examine across intervening status calculations.
expect :: String -> String -> Either String Unit
expect expected found =
  if expected == found then Right unit
  else Left ("Expected " <> expected <> ", found " <> found)

errors :: String -> String -> Array String
errors expected found =
  if expected == found then []
  else ["Expected " <> expected <> ", found " <> found]

-- Composed checks: the result of the name check remains needed while
-- statusText is evaluated for the status check.
validateJob :: String -> Status -> Either String Unit
validateJob name status =
  expect "report" name
    *> expect "finished" (statusText status)

-- This equivalent version is a regression case for optimizations that inline
-- or move let bindings: the name check's result should remain available to
-- *> after evaluating the case in statusText.
validateJobNamed :: String -> Status -> Either String Unit
validateJobNamed name status =
  let
    nameCheck = expect "report" name
    statusCheck = expect "finished" (statusText status)
  in nameCheck *> statusCheck

-- This version accumulates both errors. Optimizations that fuse the checks
-- with concatenation or eliminate intermediate arrays should still include
-- the name error after evaluating the case in statusText.
collectJobErrors :: String -> Status -> Array String
collectJobErrors name status =
  errors "report" name
    <> errors "finished" (statusText status)

main :: Effect Unit
main = do
  assert case chooseWithFallback (Word 1 "old") "new" of
    Word 0 "new" -> true
    _ -> false

  assert (validateJob "report" Finished == Right unit)
  assert (validateJob "wrong-name" Finished == Left "Expected report, found wrong-name")
  assert (validateJob "report" Running == Left "Expected finished, found running")

  assert (validateJobNamed "report" Finished == Right unit)
  assert (validateJobNamed "wrong-name" Finished == Left "Expected report, found wrong-name")
  assert (validateJobNamed "report" Running == Left "Expected finished, found running")

  assert (collectJobErrors "report" Finished == [])
  assert (collectJobErrors "wrong-name" Finished == ["Expected report, found wrong-name"])
  assert (collectJobErrors "wrong-name" Running ==
    [ "Expected report, found wrong-name"
    , "Expected finished, found running"
    ])
