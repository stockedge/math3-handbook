---
title: 「条件に依存するタイプ」
---

F4 はLean (@sec:typ-dependent) の型のファミリーに対応しました。`Fin n` は `n` より下の数値を保持し、`Vector α n` は長さ `n` のリストを保持し、ステートメント `P n` は各 `n` の証明の型を提供します。このような族の項を返す関数には依存関数型 (@def:typ-dependent-function-type) があり、その結果の型によって引数が指定されます。

```lean
#check @Vector.replicate
example : Vector Nat 3 := Vector.replicate 3 0
example (n : Nat) : Fin (n + 1) := 0
example : ∀ n : Nat, n + 0 = n := fun _ => rfl
```

```text
@Vector.replicate : {α : Type u_1} → (n : Nat) → α → Vector α n
```

システム F にはそのような型はありません。`3` などの用語がその型内に現れることはありません。

3 つの点が変わります。新しいタイプ フォーマー Π (@sec:dept-pi) と Σ (@sec:dept-sigma) が存在し、以前のシステムは 1 つの立方体の角 (@sec:dept-cube、@sec:dept-coc) になり、チェッカーが計算する必要があります。 `n + 0` は `n` に計算されるため、上記の最後の行は型チェックを行います。 @sec:dept-checking は、チェッカーがそのような等価性をどのように判断するかを示し、@sec:dept-lean はLeanに戻ります。

正式なシステムでの実行例では、次の定数が使用されます。

$$ \mathrm{Nat} : \mathrm{Type}, \quad \mathrm{zero} : \mathrm{Nat}, \quad \mathrm{succ} : \mathrm{Nat} \to \mathrm{Nat}, \quad \mathrm{Vec} : \mathrm{Nat} \to \mathrm{Type}, $$ {#eq:dept-signature}

$$ \mathrm{nil} : \mathrm{Vec}\,\mathrm{zero}, \qquad \mathrm{cons} : \Pi n{:}\mathrm{Nat}.\ \mathrm{Nat} \to \mathrm{Vec}\,n \to \mathrm{Vec}\,(\mathrm{succ}\,n). $$

ベクトルは数値を保持し、$\mathrm{cons}$ は最初に尾の長さを取得します。 `examples/F7/dept` の関数 `Vectors` は、定義 $\mathrm{one} := \mathrm{succ}\,\mathrm{zero}$ を使用してこれらの定数を宣言します。

::: check chk:dept-why
1. 用語に依存するタイプは次のどれですか: `Nat → Nat`、`Fin 3`、`(n : Nat) → Fin (n + 1)`、`(α : Type) → α → α`?
2. $\mathrm{cons}\,\mathrm{zero}$の種類を書きます。
:::
