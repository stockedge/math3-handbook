---
title: 決定可能な提案
---

プログラムはブール値に基づいて分岐できますが、命題に基づいて分岐することはできません。Leanでは、`Prop` と `Bool` は異なるタイプです。命題は証明のタイプであり、ブール値は 2 つの値の 1 つです。それなのに、`if` の後に命題を付けて `if n % 2 = 0 then ... else ...` と書きます。このセクションでは、これを機能させるクラスと、インスタンスが存在しない場合に何が起こるかを示します。

## 決定可能なクラス

```lean
#check @ite
#print Decidable
```

```text
@ite : {α : Sort u_1} → (c : Prop) → [h : Decidable c] → α → α → α
class Decidable (p : Prop) : Type
number of parameters: 1
fields:
  Decidable.decide : Bool
  Decidable.reflects_decide : (decide p).Reflects p
constructor:
  Decidable.intro {p : Prop} (decide : Bool) (reflects_decide : decide.Reflects p) : Decidable p
```

関数 `ite` は、Leanの `if` です。その条件 `c` は命題であり、`Decidable c` のインスタンスを取ります。このインスタンスはブール値 `decide` を保持し、そのブール値が `p` を反映する証明を保持します。つまり、`p` が保持される場合は `true`、`p` が失敗する場合は `false` になります。 `if` はブール値で分岐します。

::: definition def:cls-decidable (Decidable proposition) {lean="none: the class Decidable of the core library"}
命題 $p$ は、`Decidable p` のインスタンス (ブール値) が存在する場合に**決定可能**であり、$p$ が成り立つ場合にそのブール値が `true` であるという証明が付きます。述語は、その各値が決定可能である場合に決定可能です。
:::

コア ライブラリと Mathlib には、プログラムがテストできる命題のインスタンスがあります。自然数の等価性と順序は決定可能であり、決定可能な命題の接続詞も同様です。

```lean
#synth DecidableEq ℕ
#print instDecidableEqNat
#check @instDecidableAnd
#synth Decidable (3 < 5 ∧ 2 ∣ 8)
#synth Decidable (Nat.Prime 97)
```

```text
instDecidableEqNat
@[instance_reducible] def instDecidableEqNat : DecidableEq ℕ :=
Nat.decEq
@instDecidableAnd : {p q : Prop} → [dp : Decidable p] → [dq : Decidable q] → Decidable (p ∧ q)
instDecidableAnd
Nat.decidablePrime 97
```

`Nat.decEq`は2つの自然数を比較する関数で、`instDecidableAnd`は$p$と$q$の判定から$p \land q$を判定します。インスタンス検索は、セクション 4.4 のモジュールを構築したように、これらのルールから複合命題の決定を構築します。 @fig:cls-decidable は、命題からブール値への道を示します。

::: figure fig:cls-decidable {fig=f4-cls-decidable width=1.0}
命題からブール値へ。インスタンス検索により、`Decidable p` のインスタンスが得られます。そのフィールド `decide` はブール値であり、その 2 番目のフィールドはブール値を `p` にリンクします。 `if` はブール値に基づいて分岐します。戦術 `decide` は、それが `true` であることを確認し、`p` の証明を取得します。 `∀ x : ℝ, x = x` の場合、検索は失敗し、どちらのステップも実行できません。
:::

関数 `decide` は決定可能な命題をブール値に変換し、`#eval` はそれを単独で実行します。

```lean
#eval (10 : ℕ) ∣ 30
#eval decide ((7 : ℕ) < 3)
#eval decide (∃ n, n < 5 ∧ n * n = 9)
#eval decide (∀ n < 20, n * n ≠ 50)
def F4.parity (n : ℕ) : String := if n % 2 = 0 then "even" else "odd"
#eval F4.parity 7
```

```text
true
false
true
true
"odd"
```

3 行目と 4 行目には量化子があります。すべての自然数にわたる量化子は一般に決定可能ではありませんが、境界があるものは次のとおりです。インスタンスは境界以下の各 $n$ をテストします。

## 戦術が決まる

戦術 `decide` は、計算によって決定可能な命題であることが証明されています。インスタンスのブール値を評価し、ブール値が `true` の場合、フィールド `reflects_decide` が証明を示します。 `show_term` を使用すると、Lean は戦術によって作成された用語を出力します。

```lean
example : Nat.Prime 97 := by show_term decide
```

```text
Try this:
  [apply] exact of_decide_eq_true (id (Eq.refl true))
```

証明は `Eq.refl true`、証明は `true = true` です。計算によって両側が等しいため、カーネルはこれを `decide (Nat.Prime 97) = true` の証明として受け入れます。補題 `of_decide_eq_true` は `Nat.Prime 97` を与えます。したがって、カーネル自体は、`Nat.decidablePrime` のトライアル分割を使用して素数性のテストを実行します。カーネルが各ステップをチェックするため、これは安全です。多数の場合は遅くなります。第 3 章では、カーネルの代わりにコンパイルされたコードを実行し、公理を追加する `native_decide` について説明しました。

## 決定なし

実数が等しいかどうかはプログラムでは決定できません。 Mathlib では、実数は有理数のコーシー数列のクラスです。無限に多くの項を調べる必要があるため、このような 2 つのシーケンスが同じ制限を持つかどうかをテストするプログラムはありません。したがって、インスタンスの検索は失敗します。

```text
#eval ∀ x : ℝ, x = x
```

```text
error: failed to synthesize
  Decidable (∀ (x : ℝ), x = x)

Hint: Additional diagnostic information may be available using the `set_option diagnostics true` command.
```

それでも、Mathlib は、古典的な論理によって各命題が決定可能であると述べています。

```lean
#check @Classical.propDecidable
```

```text
Classical.propDecidable : (a : Prop) → Decidable a
```

このインスタンスでは、選択した公理を使用します。プログラムが含まれていない状態で `Decidable p` の値が得られます。ブール値は存在しますが、何も計算されません。 Mathlib はそこから `Real.decidableEq` を作成するため、実数の型チェックのケースによる定義は実行できません。

```text
def F4.f (x : ℝ) : ℕ := if x = 0 then 0 else 1
```

```text
error: failed to compile definition, consider marking it as 'noncomputable' because it depends on 'Real.decidableEq', which is 'noncomputable'
```

```lean
noncomputable def F4.g (x : ℝ) : ℕ := if x = 0 then 0 else 1
#check F4.g
```

```text
F4.g (x : ℝ) : ℕ
```

`noncomputable` という単語は、Lean に `F4.g` のコードを作成しないように指示します。定義は依然として関数であり、`F4.g 0 = 0` など、それに関する事実を証明できます。 Mathlib の分析のほとんどは、この方法では計算できません。決定可能な命題は証明と計算が交わる数学の部分であり、そこでは `decide` という戦術が機能します。

::: check chk:cls-decidable
1. `Decidable p` インスタンスの 2 つのフィールドは何ですか?
2. `#eval decide (∀ n < 20, n * n ≠ 50)` は機能するのに、`ℕ` 全体に対する量化子は機能しないのはなぜですか?
3. `def F4.f (x : ℝ) : ℕ := if x = 0 then 0 else 1` が失敗するのはなぜですか? `noncomputable` は何を変更しますか?
:::
