module Test.Utils where

import Prelude

import Effect (Effect)

type AlmostEff = Effect Unit

assert :: String -> Boolean -> AlmostEff
assert msg condition = if condition then pure unit else throwErr msg

foreign import throwErr :: String -> AlmostEff
