---
title: リーンでの再帰
---

このセクションでは、Lean と Mathlib の帰納法、再帰法、および固定点について説明します。以前と同様に、Lean を実行しなくても読むことができ、テキストで各行の説明が行われます。すべてのリストは Lean 4 と Mathlib でチェックされました。

## 誘導

Mathlib は、タイプ `α` 上の関係 `r : α → α → Prop` は `WellFounded r` として十分に根拠があると述べています。この定義では、各要素にアクセス可能であると記載されており、その要素から永久に下に戻ることはできません。 Mathlib は、これが @def:tfr-well-founded (空ではない各セットの最小要素) と同じであることを証明します。

```lean
example {α : Type} (r : α → α → Prop) (hr : WellFounded r) (P : α → Prop)
    (h : ∀ x, (∀ y, r y x → P y) → P x) (a : α) : P a :=
  hr.induction a h

example (P : Ordinal → Prop) (h : ∀ o, (∀ o' < o, P o') → P o) (o : Ordinal) : P o :=
  WellFoundedLT.induction o h

example : WellFounded (fun x y : ZFSet => x ∈ y) :=
  ZFSet.mem_wf
```

最初の例は @prop:tfr-well-founded-induction で、セット $X$ の代わりにプロパティ `P` があります。仮説 `h` は次のように述べています。`P` が `x` の各先行 `y` で成立する場合、それは `x` でも成立します。 2 番目の例は、Mathlib の順序数に関する @thm:tfr-induction のパート 2 です。名前は、`Ordinal` 上の `<` が十分に根拠があり、`WellFoundedLT.induction` がその上での帰納であることを示しています。 3 番目の例は、@prop:tfr-epsilon-well-founded のパート 1 です。ZFC の Mathlib モデルのセットのメンバーシップには十分な根拠があります。

## 再帰

再帰定理は `WellFounded.fix` です。これは、`x` からの `x` の値と `x` の前の値を与えるルール `G` を受け取り、@thm:tfr-recursion-wf の関数 $F$ を返します。

```lean
example {α β : Type} (r : α → α → Prop) (hr : WellFounded r)
    (G : ∀ x, (∀ y, r y x → β) → β) (x : α) :
    WellFounded.fix (C := fun _ => β) hr G x
      = G x (fun y _ => WellFounded.fix (C := fun _ => β) hr G y) :=
  WellFounded.fix_eq hr G x
```

補題 `WellFounded.fix_eq` は定理の方程式です。`x` の値は、`x` と、各先行値 `y` の値を送信する関数に適用される `G` です。値は `β` 型にあります。 `G` の 2 番目の引数は、`y` が `x` の前身であることの証明を取るため、制限 $F \restriction \operatorname{pred}_R(x)$ になります。引数 `(C := fun _ => β)` は、値の型が `x` に依存しないことを示します。

## 3つのケース

順序数については、Mathlib は @prop:tfr-three-cases の 3 つのケースを `Ordinal.limitRecOn` として帰納的に与えます。このリストでは、@ex:tfr-iterates の反復を定義し、3 つのルールをチェックします。

```lean
noncomputable def iter (f : Ordinal → Ordinal) (a o : Ordinal) : Ordinal :=
  Ordinal.limitRecOn o a (fun _ b => f b) (fun o _ g => ⨆ x : Set.Iio o, g x.1 x.2)

example (f : Ordinal → Ordinal) (a : Ordinal) : iter f a 0 = a :=
  Ordinal.limitRecOn_zero ..

example (f : Ordinal → Ordinal) (a o : Ordinal) : iter f a (o + 1) = f (iter f a o) :=
  Ordinal.limitRecOn_add_one ..

example (f : Ordinal → Ordinal) (a o : Ordinal) (h : Order.IsSuccLimit o) :
    iter f a o = ⨆ x : Set.Iio o, iter f a x.1 :=
  Ordinal.limitRecOn_limit _ _ _ _ h
```

定義 `iter f a o` は、$F(0) = a$、$F(\beta + 1) = f(F(\beta))$、および限界値の $F(o)$ です。 `o` の後の 3 つの引数が 3 つのケースです。 `0` の値は `a` です。後続のルールは、以前の値 `b` から `f b` を受け取ります。制限 `o` のルールは関数 `g` を受け取り、`o` より下の各順序数の値を与えます。 `o` より下の順序数の集合 `Set.Iio o` に対するこれらの値の最高値 `⨆` を返します。 `noncomputable` という単語は、順序数が有限オブジェクトではないため、Lean がこの定義をプログラムとして実行できないことを示しています。 3 つの例では、@prop:tfr-three-cases の 3 つのルールが示されており、`Order.IsSuccLimit o` では、`o` が制限であることが示されています。

## 通常の関数と固定小数点

```lean
example (a : Ordinal) : Order.IsNormal (a + ·) :=
  Ordinal.isNormal_add_right a

example (f : Ordinal → Ordinal) (hf : Order.IsNormal f) (a : Ordinal) :
    f (Ordinal.nfp f a) = Ordinal.nfp f a :=
  Ordinal.nfp_fp hf a

example (f : Ordinal → Ordinal) (a : Ordinal) (n : ℕ) : f^[n] a ≤ Ordinal.nfp f a :=
  Ordinal.iterate_le_nfp f a n

example : Ordinal.nfp (Ordinal.omega0 + ·) 0 = Ordinal.omega0 * Ordinal.omega0 :=
  Ordinal.nfp_add_zero Ordinal.omega0

example (f : Ordinal → Ordinal) (hf : Order.IsNormal f) (a : Ordinal) : a ≤ f a :=
  hf.strictMono.le_apply
```

`Order.IsNormal f` は @def:tfr-normal で、最初の例は @ex:tfr-normal-examples のパート 1 です。次の固定点である Mathlib の `Ordinal.nfp f a` は、$f^n(a)$ の `f^[n] a` で書かれた $\sup_n f^n(a)$ です。 2 番目と 3 番目の例は、@thm:tfr-fixed-point のパート 1 です。これは固定点であり、各反復の上にあります。 4 番目の例は @sec:tfr-normal です。$\alpha \mapsto \omega + \alpha$ の最初の固定点は $\omega \cdot \omega = \omega^2$ で、`Ordinal.omega0` は $\omega$ です。最後の例は、通常の関数の @ex:tfr-increasing です。

## モストウスキーの崩壊はありません

Mathlib にはモストウスキー崩壊がなく、@thm:tfr-mostowski のリストはありません。これは、@ex:tfr-collapse-well-order での適切な順序のケースです。`Ordinal.type` は、その順序に適切な順序を送信します。 `Ordinal.typein` は、@sec:wo-lean と同様に、その下のセグメントの順序数にポイントを送信します。メンバーシップの場合、`ZFSet.mem_wf` および再帰 `WellFounded.fix` は、証明で使用されるすべての部分を提供します。

::: check chk:tfr-lean
1. `WellFounded.fix` のリストで、`G` の 2 番目の引数の型は何ですか?また、それは章のどのセットを表しますか?
2. `iter` の 3 つのケースのうちどれが、どのセットに対して上限を使用しますか?
3. `f^[n] a` とはどういう意味ですか? `f a = a`の場合、`Ordinal.nfp f a`とは何ですか?
:::
