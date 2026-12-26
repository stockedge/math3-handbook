---
title: リーンにおけるカーディナリティ
---

このセクションでは、Lean と Mathlib がこの章の結果をどのように述べているかを示します。 @sec:functions-in-lean と同様に、Lean を実行しなくても読むことができ、テキストで各行の説明が行われます。すべてのリストは Lean 4 と Mathlib でチェックされました。

## データとしての全単射

Mathlib は、`α` と `β` の 2 つの型間の全単射を、`α ≃ β` 型の同値として書き込みます。同値とは、`α` から `β` への関数 `toFun`、戻る関数 `invFun`、および 2 つの関数が互いに逆であることの `left_inv` と `right_inv` の証明という 4 つのもののパッケージです。これは、実際に最も役立つ @thm:bijective-iff-inverse の形式です。2 つの集合が等数であることを示すには、関数とその逆関数を与え、2 つの方程式をチェックします。

これが@ex:card-even-numbersの全単射です。 Lean では、偶数はサブタイプ `{n : ℕ // Even n}` を形成します。その要素は、数値とそれが偶数である証明のペアです。

```lean
def evenEquiv : ℕ ≃ {n : ℕ // Even n} where
  toFun n := ⟨2 * n, even_two_mul n⟩
  invFun m := m.1 / 2
  left_inv n := by
    show 2 * n / 2 = n
    omega
  right_inv m := by
    obtain ⟨k, hk⟩ := m.2
    ext
    show 2 * (m.1 / 2) = m.1
    omega

#eval (evenEquiv 7).1                    -- 14
#eval evenEquiv.symm ⟨10, by decide⟩     -- 5
```

関数 `toFun` は、`n` を `2 * n` と、$2n$ が偶数であることを証明する Mathlib の `even_two_mul n` のペアに送信します。逆 `invFun` は、ペア `m` の数値 `m.1` を取得して半分にします。証明 `left_inv` は $2n / 2 = n$ と言い、自然数の 2 による除算を知っているため、@sec:functions-in-lean の戦術 `omega` はそれを証明します。証明 `right_inv` は、偶数 $m$ を半分または 2 倍すると、$m$ が返されることを示さなければなりません。 `obtain ⟨k, hk⟩ := m.2` という行は、$m$ が `hk : m.1 = k + k` を含む $k$ にさえ含まれるという証拠を解凍します。 `ext` という行は、ペアの方程式をその数の方程式に還元し、`omega` は `hk` で終了します。 `evenEquiv.symm` という名前は逆等価です。

Mathlib には多くの等価物が用意されています。たとえば、`Equiv.intEquivNat : ℤ ≃ ℕ` は、@ex:card-integers のように、整数と自然数の間の全単射です。

## 鳩の穴の原理

有限型の場合、Mathlib の要素数は `Fintype.card α` で、`Fin n` は要素 $n$ の型 $\{0, 1, \dots, n - 1\}$ です。鳩の巣原理 (@cor:card-pigeonhole) は補題 `Fintype.exists_ne_map_eq_of_card_lt` です。

```lean
example (f : Fin 5 → Fin 4) : ∃ x y, x ≠ y ∧ f x = f y :=
  Fintype.exists_ne_map_eq_of_card_lt f (by simp)
```

補題には仮説 `Fintype.card (Fin 4) < Fintype.card (Fin 5)` が必要です。戦術 `simp` は、補題 `Fintype.card_fin` を使用して両側を 4 と 5 に書き換え、$4 < 5$ をチェックします。

## 可算集合

Mathlibの`Countable α`には、`α`から`ℕ`への単射関数があり、これは@prop:countable-iff-injectionの形式2であると書かれています。セット `s : Set α` の場合、ステートメントは `s.Countable` です。 Mathlib は多くの可算型を知っており、Lean は $\mathbb{Q}$ が可算である (@thm:rationals-countable) という証明をそれ自体で見つけます。

```lean
example : Countable ℚ := inferInstance

example : Countable (ℕ × ℕ) := by
  rw [countable_iff_exists_injective]
  exact ⟨Nat.pairEquiv, Nat.pairEquiv.injective⟩

example {α : Type} (A B : Set α) (hA : A.Countable) (hB : B.Countable) :
    (A ∪ B).Countable :=
  hA.union hB
```

`inferInstance` という単語は、型に関する既知の事実のリストでその事実を検索するように Lean に要求します。 2 番目の証明は @prop:card-pairing に続きます。`countable_iff_exists_injective` は目標を「`ℕ` への単射関数がある」に変換し、`Nat.pairEquiv : ℕ × ℕ ≃ ℕ` のペアにより 1 が得られます。 3 番目の証明は @prop:card-union-two で、補題は `Set.Countable.union` です。

Mathlib のペアリング `Nat.pair` は、Cantor のペアリング @sec:countable-sets ではありません。グリッドを対角線ではなく正方形のシェルで埋めます。`Nat.pair 3 4` は 19、`Nat.unpair 100` は `(0, 10)` です。どちらも全単射であり、補題 `Nat.unpair_pair` は、`Nat.unpair` が `Nat.pair` を元に戻すことを示しています。

## 対角論とカントールの定理

0 と 1 のシーケンスは関数 `ℕ → Bool` で、0 と 1 には `false` と `true` があり、そのようなシーケンスのリストは関数 `f : ℕ → ℕ → Bool` です。 @thm:cantor-diagonal は次のとおりです。

```lean
theorem diagonal (f : ℕ → ℕ → Bool) : ¬ Function.Surjective f := by
  intro hf
  obtain ⟨k, hk⟩ := hf (fun n => !f n n)
  have h := congrFun hk k
  simp at h
```

証明は文章の証明です。否定を証明するために、`intro hf` は `f` が全射であると仮定し、目標は `False` になります。シーケンス `fun n => !f n n` は $d$ です。シンボル `!` は `true` と `false` を反転するため、その項 $n$ は反転された対角エントリ $f(n)_n$ です。 `f` は全射なので、`obtain` は `hk : f k = fun n => !f n n` と合わせて `k` になります。 `k` の両辺を適用すると、補題 `congrFun` により `h : f k k = !f k k` が得られます。その反転に等しいブール値はなく、`simp` はこの矛盾を見つけます。

カントールの定理 (@thm:cantor-power-set) は、Mathlib では `Function.cantor_surjective` として存在します。本文にあるように、ケースバイケースで手作業で証明します。

```lean
theorem cantor {α : Type} (f : α → Set α) : ¬ Function.Surjective f := by
  intro hf
  obtain ⟨a, ha⟩ := hf {x | x ∉ f x}
  by_cases h : a ∈ f a
  · have h' : a ∉ f a := by
      rw [ha] at h
      exact h
    exact h' h
  · have h' : a ∈ f a := by
      rw [ha]
      exact h
    exact h h'
```

一行ずつ読んでみてください。

- `obtain ⟨a, ha⟩ := hf {x | x ∉ f x}` は、要素 $a$ に `ha : f a = {x | x ∉ f x}`、つまり $f(a) = D$ を与えます。
- `by_cases h : a ∈ f a` は証明をテキストの 2 つのケースに分割します。各ケースはドットで始まります。
- 最初のケースでは、`rw [ha] at h` は `h : a ∈ f a` を `a ∈ {x | x ∉ f x}`、つまり $a \notin f(a)$ に変換します。したがって、$a \in f(a)$ と $a \notin f(a)$ の両方があり、`exact h' h` はステートメントに否定を適用し、`False` を証明します。
- 2 番目のケースでは、`h` は $a \notin f(a)$ となります。次に、`rw [ha]` は、ゴール `a ∈ f a` を `a ∈ {x | x ∉ f x}`、つまり `h` に変換します。ここでもステートメントとその否定があります。

Mathlib の補題を使用すると、証明は 1 行で、可算集合のリスト形式で $\mathcal{P}(\mathbb{N})$ (@cor:card-power-nat-uncountable) の不可算性が得られます。

```lean
example {α : Type} (f : α → Set α) : ¬ Function.Surjective f :=
  Function.cantor_surjective f

example : ¬ Countable (Set ℕ) := by
  intro h
  obtain ⟨f, hf⟩ := (countable_iff_exists_surjective).mp h
  exact Function.cantor_surjective f hf
```

## シュレーダー・バーンスタインの定理

Mathlib は @thm:schroeder-bernstein を `Function.Embedding.schroeder_bernstein` として証明します。

```lean
example {α β : Type} (f : α → β) (g : β → α)
    (hf : Function.Injective f) (hg : Function.Injective g) :
    ∃ h : α → β, Function.Bijective h :=
  Function.Embedding.schroeder_bernstein hf hg
```

Mathlib の証明では、集合 $C$ を、集合 $C_n$ の和集合としてではなく、集合上のマップの不動点として見つけます。セットと全単射は同じです。$C$ では $f$、残りでは $g$ の逆です。 Mathlib には、`Cardinal` 型として @sec:continuum-choice の基数もあります。そこでは、カントールの定理は `Cardinal.cantor` であり、各基数 $\kappa$ に対して $\kappa < 2^\kappa$ となります。

::: check chk:card-lean
1. `evenEquiv` の `evenEquiv.symm ⟨10, by decide⟩` の値は何ですか? それは定義のどの行で計算されますか?
2. 証明 `diagonal` で、テキストの表記における数列 `fun n => !f n n` の用語 `n` は何ですか?
3. 証明 `cantor` で `intro hf` の後に残る目標は何ですか?
:::
