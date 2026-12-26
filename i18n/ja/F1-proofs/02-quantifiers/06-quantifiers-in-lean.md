---
title: リーンにおける量指定子
---

@sec:lean では $p \wedge q$ の証明がペアであり、$p \Rightarrow q$ の証明は $p$ の証明を $q$ の証明に変換するマシンでした。量化子も同じ考え方に従います。 「すべての人に」の証明とは、オブジェクトを受け取り、それに関する証明を返すマシンです。 「存在する」という証明は、目撃者とその目撃者に関する証明のペアです。このセクションでは、両方を短い無駄のない線で示します。前と同様に、行は読み取り用です。これらを Web エディターに入力すると、Lean がそれらを受け入れるかどうかを確認できます。

## すべては関数だから

Lean では、$\forall n \in \mathbb{N}, \; P(n)$ は `∀ n : ℕ, P n` と書かれます。 Lean は、$P(n)$ の代わりにスペースを入れて `P n` と書き込み、コロンは文字が存在する場所を示します。 `∀` を `\forall` として入力し、`ℕ` を `\N` として入力します。その証拠を含む声明は次のとおりです。

```lean
example : ∀ n : ℕ, n + 0 = n := fun n => rfl
```

証明 `fun n => rfl` は関数です。自然数 `n` を指定すると、計算による `n + 0 = n` の証明である `rfl` を返します。これは、「for all」を含むステートメントに対する @sec:for-all-there-exists の証明です。任意の `n` をとり、それに対する主張を証明します。 In Lean the arbitrary object is the input of the function. @fig:quant-lean-forall は、各数値をプルーフに送信するマシンとして、`∀ n, P n` のプルーフ `h` を描画します。

::: figure fig:quant-lean-forall {fig=f1-lean-forall width=0.75}
$\forall n, \; P\,n$ の証明 `h` は関数です。各自然数 $n$ を $P\,n$ の証明に送信します。 $\exists n, \; n \cdot n = 49$ の証明は、証人 7 と証人が機能する証明のペアです。
:::

「すべての人に」の証明を使用するには、関数を数値に適用するのと同じように、オブジェクトに証明を適用します。 `h` が `∀ n : ℕ, 0 < n + 1` を証明する場合、`h 5` は `0 < 5 + 1` を証明します。

```lean
example (h : ∀ n : ℕ, 0 < n + 1) : 0 < 5 + 1 := h 5
```

## ペアが存在します

`∃ n : ℕ, P n` の証明は山括弧で囲まれたペアです。最初に証人、次に証人が所有権を持っているという証明です。

```lean
example : ∃ n : ℕ, n * n = 49 := ⟨7, rfl⟩
```

証人は7で、`rfl`は計算により`7 * 7 = 49`を証明します。 「存在する」という証明 `h` を使用するには、ペアを分解します。 `let ⟨n, hn⟩ := h` 行は、証人に `n` という名前を与え、証明に `hn` という名前を与えます。 `hn` が言っていること以外、`n` について何も知りません。これは、任意の 2 つのドメイン `α` および `β` 上の 2 文字の述語 `P` に対する、Leanの @prop:exists-forall-implies-forall-exists です。

```lean
theorem exists_forall_imp {α β : Type} (P : α → β → Prop)
    (h : ∃ y, ∀ x, P x y) : ∀ x, ∃ y, P x y :=
  let ⟨y, hy⟩ := h
  fun x => ⟨y, hy x⟩
```

言葉の証拠として読んでみてください。 `h` から証人 `y` と `∀ x, P x y` の証拠 `hy` を取得します。ここで、`∀ x, ∃ y, P x y` を証明する必要があるため、`x` の関数を与えます。 `x` ごとに、`P x y` の証人 `y` と証明 `hy x` のペアを返します。証人 `y` は各 `x` で同じです。それがオープニングのマスターカードです。

@ex:quant-game-integersのゲームも短いラインです。証明者の規則、答え $-x$ は証明の関数であり、`by ring` は代数 $x + (-x) = 0$ をチェックします。

```lean
example : ∀ x : ℤ, ∃ y : ℤ, x + y = 0 := fun x => ⟨-x, by ring⟩
```

## 否定とプッシュ Not

Mathlib には、`not_forall` および `not_exists` という名前で @sec:negating-quantifiers のスワップ ルールがあります。

```lean
example (P : ℕ → Prop) : (¬ ∀ n, P n) ↔ ∃ n, ¬ P n := not_forall

example (P : ℕ → Prop) : (¬ ∃ n, P n) ↔ ∀ n, ¬ P n := not_exists
```

長いステートメントの場合、Mathlib には、各量化子でのスワップ ルールを使用して、各 `¬` をどこまでも押し込む `push Not` という戦術があります。 Mathlib の古いバージョンでは、この戦術を `push_neg` と呼びます。戦術とは、目標を変更する命令であり、証明する必要があるステートメントです。 `by` という単語から戦術のリストが始まります。すべての自然数が 5 より小さいわけではないことの証明は次のとおりです。

```lean
example : ¬ ∀ n : ℕ, n < 5 := by
  push Not
  exact ⟨5, le_refl 5⟩
```

`push Not` の次の目標は `∃ n, 5 ≤ n` です。 `exact` という行は、証人 5 と `5 ≤ 5` の証拠 `le_refl 5` のペアを示します。同様に、@ex:quant-game-integers の 2 番目のゲームは、整数 $y$ が各 $x$ に対して $x + y = 0$ を持たないことの証明になります。

```lean
example : ¬ ∃ y : ℤ, ∀ x : ℤ, x + y = 0 := by
  push Not
  intro y
  exact ⟨1 - y, by omega⟩
```

`push Not` の次の目標は `∀ y, ∃ x, x + y ≠ 0` です。戦術 `intro y` は任意の `y` を取ります。次に、`exact` は疑問者の答え $x = 1 - y$ を返し、整数に対する線形演算の戦術である `omega` は $(1 - y) + y \ne 0$ をチェックします。第 3 章では戦術について詳しく説明します。

## まさに 1 つ

Leanは、$\exists! \, x$ を `∃! x` と書き込みます。証明は証人であり、それが機能するという証明であり、互いの解を証人に等しいという証明に変える関数です。

```lean
example : ∃! x : ℕ, x + 2 = 5 := ⟨3, rfl, fun y hy => by omega⟩
```

3 つの部分は @def:unique-existence と一致します。証人 3、`3 + 2 = 5` の証明 `rfl`、および `y` と `hy : y + 2 = 5` のそれぞれについて、`omega` による `y = 3` の証明です。

::: check chk:quant-lean
1. 本書の記号に `∀ x : ℤ, ∃ y : ℤ, y > x` という文を書いてください。本当ですか？
2. `⟨4, rfl⟩ : ∃ n : ℕ, n + n = 8` の証人は何ですか?
3. `push Not` の次の `¬ ∃ n : ℕ, ∀ m : ℕ, m ≤ n` の目標は何ですか?
:::
