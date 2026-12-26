---
title: タイプとしてのセット
---

集合 `s : Set α` は述語ですが、多くのステートメントには型 (関数のドメイン、`Equiv` 内の項の型、または構造体のキャリア) が必要です。セクション 4.2 ではサブタイプ `{x : α // p x}` (@def:cls-subtype) に対応しました。このセクションでは、Mathlib が各セットをそのようなサブタイプに変換することと、これが関数とその証明に何を意味するかを示します。

## セットから型への強制法

Lean が型を予期する場所にセットが出現すると、Lean は強制法 `↥s` を挿入します。これはサブタイプ `{x : α // x ∈ s}` であり、その用語は要素とメンバーシップの証明のペアです。

```lean
def F4.nonneg : Set ℝ := {x | 0 ≤ x}

def F4.two : F4.nonneg := ⟨2, by norm_num [F4.nonneg]⟩

#check F4.two
#check (F4.two : ℝ)
```

```text
F4.two : ↑F4.nonneg
↑F4.two : ℝ
```

`F4.two` の型は `↑F4.nonneg` として出力されます。矢印は、セットの型への強制法を示します。 2 行目は、サブタイプの項から `ℝ` のその値 (`Subtype.val`) に強制法的に戻します。 `x : ↥s` の場合、値は `x.val` または `(x : α)` で、メンバーシップの証明は `x.property` または `x.2` です。 @fig:sfq-subtype は 2 つの方向を描画します。

::: figure fig:sfq-subtype {fig=f4-sfq-subtype width=1.0}
非負の実数のセット `s` のサブタイプ `↥s`。その各項は実数と、その数値が `s` にあることの証明 `h` のペアであり、`Subtype.val` はそのペアを数値に送信します。数値 `-1` は実数ですが、それにマッピングされる `↥s` の項はありません。
:::

強制法はすべてのセットに対して機能します。セット全体 `Set.univ` が型になり、関数はセットとその要素を受け取ることができます。

```lean
#check ((Set.univ : Set ℕ) : Type)
#check fun (s : Set ℕ) (x : s) => x.val + 1
```

```text
↑Set.univ : Type
fun s x => ↑x + 1 : (s : Set ℕ) → ↑s → ℕ
```

2 番目のタイプは、第 2 章にあるように、依存関数タイプです。引数 `x` のタイプは、引数 `s` に依存します。

## セット上の関数

F1 は多くの場合、関数をそのドメインの一部に制限します。二乗法は、`ℝ` では単射的ではありませんが、非負の実数では単射的です。 Lean では、これを 2 つの言い方で言います。最初の方法は、サブタイプに関数を定義します。その値もサブタイプ内に存在する必要があるため、各値には証明が含まれます。

```lean
def F4.sq : F4.nonneg → F4.nonneg := fun x => ⟨(x : ℝ) ^ 2, by
  show (0 : ℝ) ≤ (x : ℝ) ^ 2
  positivity⟩

example : Function.Injective F4.sq := by
  intro x y h
  have hx : (0 : ℝ) ≤ x := x.2
  have hy : (0 : ℝ) ≤ y := y.2
  have h' : (x : ℝ) ^ 2 = (y : ℝ) ^ 2 := congrArg Subtype.val h
  apply Subtype.ext
  nlinarith [sq_nonneg ((x : ℝ) - y), sq_nonneg ((x : ℝ) + y)]
```

`show` 行は、メンバーシップ `(x : ℝ) ^ 2 ∈ F4.nonneg` を不等式に展開し、`positivity` が証明します。単射の証明では、`h` はペアの方程式です。 `congrArg Subtype.val h` という用語はそれを値の方程式に変換し、`Subtype.ext` は同じ方法で目標 `x = y` を `(x : ℝ) = y` に還元します。証明が無関係であるため、メンバーシップの証明は方程式に関与しません。

2 番目の方法では、`ℝ` で関数を維持し、`Set.InjOn` を使用してセットでの単射を示します。

```lean
example : Set.InjOn (fun x : ℝ => x ^ 2) {x | 0 ≤ x} := by
  intro x hx y hy h
  have hx' : 0 ≤ x := hx
  have hy' : 0 ≤ y := hy
  simp only at h
  nlinarith [sq_nonneg (x - y), sq_nonneg (x + y)]

example : ¬ Function.Injective (fun x : ℝ => x ^ 2) := by
  intro h
  have := @h (-1) 1 (by norm_num)
  norm_num at this
```

2 番目の方法は、値に証明が必要ないため、多くの場合簡単です。 Mathlib は、これを分析ステートメント (`Set.InjOn f s`、`Set.MapsTo f s t`、`Set.SurjOn f s t`) に使用します。最初の方法は、`Equiv` など、結果が型である必要がある場合に必要です。単射写像は、型に変換されたセットである範囲に等価性を与えます。

```lean
#check Equiv.ofInjective (fun n : ℕ => 2 * n) (fun a b h => by simpa using h)
```

```text
Equiv.ofInjective (fun n => 2 * n) ⋯ : ℕ ≃ ↑(Set.range fun n => 2 * n)
```

これは、@def:sfq-equiv の形式での、自然数と偶数間の F1 の全単射です。

::: check chk:sfq-subtypes
1. `x : ↥s` と `s : Set ℝ` の場合、`x.val` および `x.2` とは何ですか?
2. `F4.sq` の定義には証明が必要ですが、`fun x : ℝ => x ^ 2` には証明が必要ないのはなぜですか?
3. `Function.Injective (fun x : ℝ => x ^ 2)` または `Set.InjOn (fun x : ℝ => x ^ 2) {x | 0 ≤ x}` のどちらのステートメントが真実ですか?
:::
