---
title: Lean の依存型
---

Lean は、$\Pi x{:}A.B$ を `(x : A) → B` または `∀ x : A, B` と書き、$\Sigma x{:}A.B$ を `(x : A) × B` (`Sigma (fun x : A => B)` の表記) と書きます。

```lean
#check @Vector.append
example : ((n : Nat) → Vector Nat n) = (∀ n : Nat, Vector Nat n) := rfl
example : ((n : Nat) × Fin (n + 1)) = Sigma (fun n : Nat => Fin (n + 1)) := rfl
#check ((n : Nat) ×' n > 2)
#check {n : Nat // n > 2}
```

最初の行は、@fig:dept-opening の関数のタイプを出力します。

```text
@Vector.append : {α : Type u_1} → {n m : Nat} → Vector α n → Vector α m → Vector α (n + m)
```

## 暗黙的な引数

中括弧内の `Vector.append` のバインダーは暗黙的です。Lean はベクトルの型からそれらを見つけます。これは詳細化サービス (@def:tac-elaboration) であり、型理論の変更ではありません。カーネル (@def:tac-proof-kernel) は 5 つの引数すべてを含む項をチェックします。

@fig:dept-elaboration は 1 回の使用に従います。 `Vector.append v w` と `v : Vector Nat 2` および `w : Vector Nat 3` の場合、エラボレータはメタ変数 ${?}\alpha$、${?}n$、および ${?}m$ を作成します。問題 `Vector Nat 2 =?= Vector ?α ?n` は ${?}\alpha := \mathrm{Nat}$ と ${?}n := 2$ を与え、2 番目のベクトルは ${?}m := 3$ を与えます。カーネルは `@Vector.append Nat 2 3 v w` をチェックします。ここで、`@` は暗黙的バインダーをオフにします。

```lean
def v : Vector Nat 2 := #v[1, 2]
def w : Vector Nat 3 := #v[3, 4, 5]
#check Vector.append v w
#check @Vector.append Nat 2 3 v w
example : Vector Nat 5 := Vector.append v w
```

両方の `#check` 行で `v.append w : Vector Nat (2 + 3)` が出力されます。 `2 + 3` は `5` に計算されるため、最後の行は変換ルールを通過します。

::: figure fig:dept-elaboration {fig=f7-dept-elaboration width=1.0}
`Vector.append v w` の詳細: 各暗黙的な引数のメタ変数、`v` および `w` の型に対する統合、およびカーネルに渡される完全な用語が再チェックされます。
:::

カーネルは、@sec:dept-checking とは異なる方法で定義上の同等性を決定します。両者の頭部を比較できるまでのみ両辺を削減し、必要な場合にのみ定義を展開し、η や証明の無関連性などのルールを追加します。

## 職場でのコンバージョン

独自のベクトル型は、変換ルールが役立つところと役に立たないところを示します。 `Nat` の加算は 2 番目の引数の再帰によって定義されるため、`n + 0` は `n` まで計算しますが、`n` が変数の場合、`0 + n` は計算しません。

```lean
namespace Dept
inductive Vec (α : Type) : Nat → Type where
  | nil : Vec α 0
  | cons {n : Nat} : α → Vec α n → Vec α (n + 1)

def Vec.append {α : Type} {m : Nat} : {n : Nat} → Vec α n → Vec α m → Vec α (m + n)
  | _, .nil, w => w
  | _, .cons a v, w => .cons a (Vec.append v w)

example {α : Type} {n : Nat} (v : Vec α n) : Vec α (n + 0) := v
example {α : Type} {n : Nat} (v : Vec α n) : Vec α (0 + n) := by
  rw [Nat.zero_add]; exact v
end Dept
```

`Vec.append` の場合は、`Vec α (m + 0)` に対して `Vec α m`、および `m + (n + 1)` に対して `(m + n) + 1` が必要であり、どちらも計算によって成立します。結果タイプ `Vec α (n + m)` の場合、ケースには `0 + m` および `n + 1 + m` が必要ですが、これらは計算されません。 Lean は両方のケースを拒否し、2 番目のメッセージは次のようになります。

```text
Type mismatch
  cons a (append v w)
has type
  Vec α (n✝ + m + 1)
but is expected to have type
  Vec α (n✝ + 1 + m)
```

2 つのタイプは各数値で等しくなりますが、帰納法によるものであり、変換ルールではこのようなことは行われません。最後の例は解決策を示しています。`Nat.zero_add` による書き換えは、第 11 章の主題である `0 + n = n` (アイデンティティ タイプ) の証明に沿って目標を変更します。

::: check chk:dept-lean
1. @def:dept-pi の項として、すべてのバインダーを明示的に指定して `Vector.append` のタイプを記述します。
2. エラボレータは `Vector.append v w` の何を解決し、結果を何をチェックするのでしょうか?
3. `example {n : Nat} (v : Dept.Vec Nat n) : Dept.Vec Nat (n + 1 + 0) := Dept.Vec.cons 0 v` タイプチェックを行いますか?
:::
