---
title: ソリューション
---

## 小切手の答え

::: answer chk:cls-structures
1. `F4.Point.mk 2 3`、`⟨2, 3⟩`、および `{ x := 2, y := 3 }`。それぞれのタイプはコンテキストから既知の `F4.Point` です。
2. `⟨1, 2⟩` という用語は `F4.Point.mk 1 2` であり、コンストラクターの射影 `y` はフィールドに計算されます: `F4.Point.y (F4.Point.mk 1 2)` は `2` になります。計算すると両辺は等しいので、`rfl`が証明となります。
3. いいえ。コンストラクターには `0 < 0` 型の 3 番目の引数が必要ですが、この命題は偽です。そのため、それを証明する戦術はなく、その型を持つ項もありません。
:::

::: answer chk:cls-subtypes
1. `F4.seven : {n : ℕ // n.Prime}`、Leanは `{ n // Nat.Prime n }` および `F4.seven.val : ℕ` として印刷します。
2. いいえ。サブタイプはタイプであり、`Type` の用語です。集合 `{n : ℕ | n.Prime}` は、`ℕ` の述語である `Set ℕ` の項です。集合の要素は自然数であり、メンバーシップはそれに関する命題です。サブタイプの要素は、自然数と証明のペアです。
3. 結果のタイプは `{k : ℕ // Even k}` で、`m.val + n.val` のタイプは `ℕ` です。強制法では数値が偶数であることを証明できないため、Leanには `ℕ` からサブタイプへの強制法はありません。関数自体が証明を与える必要があります。
:::

::: answer chk:cls-classes
1. 発信者は `a` を与えます。 Leanは`a`の型から統合により`α`を取得し、インスタンス検索により引数`[Double α]`を見つけます。
2. エラー`failed to synthesize instance of type class Double Float`。 Lean は、`α` を `1.5 : Float` から `Float` に設定し、テーブルで `Double Float` を検索します。 `ℕ` と `String` のみにインスタンスがあるため、検索は失敗します。
3. `ℕ`。 `x` の型を固定するものは何もないため、数値 `3` と `1` はデフォルトのインスタンス (`ℕ`) を取得し、乗算により `x` が自然数になります。Leanプリントは`fun x => x * 3 + 1 : ℕ → ℕ`。
:::

::: answer chk:cls-search
1. 目標の場合は `Pi.module`、次にその 3 つのニーズ: `Semiring ℝ` の場合は `Ring.toSemiring`、`CommRing.toRing`、`Field.toCommRing`、`Real.instField`。 `AddCommMonoid ℝ` の場合は `AddCommGroup.toAddCommMonoid` および `Ring.toAddCommGroup`、表の `Ring ℝ`。 `Module ℝ ℝ` の場合は `Semiring.toModule`、表の `Semiring ℝ` となります。
2. `AddCommMonoid ℕ` の最初のルールは `AddCommGroup ℕ` を要求し、これは `Ring ℕ` を要求し、その検索は `Field ℕ` で失敗します。次のルールは `Semiring ℕ` を要求し、最初のルールは再び `Ring ℕ` を要求します。テーブルには解決された目標のみが保持されるため、`Ring ℕ` の失敗は記憶されません。
3. 一方のインスタンスで述べられた補助定理は、他方のインスタンスで述べられた目標には適用されません。補題を適用するには、Leanは 2 つのインスタンスを統合する必要があります。統合には証明ではなく定義上の等価性が使用されます。エラーには、同じように出力され、統一されていない 2 つの用語が表示されます。
:::

::: answer chk:cls-hierarchy
1. `DivInvMonoid G` のインスタンス。これは、乗算、1、逆数、除算、累乗とその公理、および各 $a$ の `inv_mul_cancel` と $a^{-1} a = 1$ の証明を保持します。
2. `Module R M` はセミリング `R` のみを必要とするため、1 つのクラスはリング上のモジュール、`ℤ` 上のモジュールとしての加法グループ、および `R` がフィールドであるベクトル空間をカバーします。モジュールに関する各補題は 1 回証明され、それぞれの場合に当てはまります。ベクトル空間は `Field K` の `Module K V` です。
3. 例によって、親の投影を検索します。 `AddCommGroup V` から `AddCommMonoid V`、次に `AddCommSemigroup V`、そして `AddCommMagma V` に進みます。各ステップは `AddCommGroup.toAddCommMonoid` などのインスタンスです。
:::

::: answer chk:cls-coercions
1. 2 つのキャスト: `ℕ` から `ℤ` への `Nat.cast`、次に `ℤ` から `ℚ` への `Int.cast`。Leanプリントは`↑↑n`。
2. Mathlib には、クラス `FunLike` を通じて、線形マップ用の `CoeFun` のインスタンスがあります。関数が必要な場合、Lean は構造体のフィールド `toFun` である `DFunLike.coe f` を挿入します。
3. まさに$a \le b$のとき。 $a \le b$ の場合、両側は $b - a$ になります。 $a > b$ の場合、左側は $0$ のキャスト、つまり $0$ で、右側は $b - a < 0$ です。
:::

::: answer chk:cls-decidable
1. ブール値 `decide`、および `p` が成立する場合はブール値が `true` であり、`p` が失敗する場合は `false` であるという証明 `reflects_decide`。
2. 有界量化子には、20 個の数値 $n < 20$ を 1 つずつテストするインスタンスがあります。 `ℕ` 全体の量化子には無限に多くのテストが必要ですが、Lean にはそのインスタンスがありません。
3. テスト `x = 0` には `Decidable (x = 0)` のインスタンスが必要ですが、唯一のインスタンスは `Real.decidableEq` です。これは選択した公理から来ており、コードはありません。 Lean は `F4.f` をコンパイルできないため、エラーが報告されます。 `noncomputable` では、Leanはコードを作成しません。定義は依然としてロジック内の関数であり、それに関する事実を証明することはできますが、`#eval` することはできません。
:::

## 演習の解決策

::: solution exr:cls-point-frac
```lean
namespace F4
structure Interval where
  lo : ℝ
  hi : ℝ
  lo_le : lo ≤ hi
def I01 : Interval := ⟨0, 1, by norm_num⟩
def Interval.length (I : Interval) : ℝ := I.hi - I.lo
theorem Interval.length_nonneg (I : Interval) : 0 ≤ I.length := by
  unfold Interval.length
  linarith [I.lo_le]
structure PFrac where
  num : ℕ
  den : ℕ
  num_pos : 0 < num
  den_pos : 0 < den
def a₁ : PFrac := PFrac.mk 3 4 (by norm_num) (by norm_num)
def a₂ : PFrac := ⟨3, 4, by norm_num, by norm_num⟩
def a₃ : PFrac := { num := 3, den := 4, num_pos := by norm_num, den_pos := by norm_num }
end F4
```

`length_nonneg` の証明では、区間からフィールド `I.lo_le` を取り出し、それを `linarith` に与えます。各区間にはこの証明が含まれるため、補題には仮説は必要ありません。
:::

::: solution exr:cls-add-zero
```lean
namespace F4
structure IVec where
  x : ℤ
  y : ℤ
deriving Repr
instance : Add IVec := ⟨fun v w => ⟨v.x + w.x, v.y + w.y⟩⟩
instance : Zero IVec := ⟨⟨0, 0⟩⟩
#eval (⟨1, 2⟩ + ⟨3, 4⟩ : IVec)
theorem IVec.add_zero' (v : IVec) : v + 0 = v := by
  show (⟨v.x + 0, v.y + 0⟩ : IVec) = v
  simp
theorem IVec.add_comm' (v w : IVec) : v + w = w + v := by
  show (⟨v.x + w.x, v.y + w.y⟩ : IVec) = ⟨w.x + v.x, w.y + v.y⟩
  rw [Int.add_comm v.x, Int.add_comm v.y]
end F4
```

```text
{ x := 4, y := 6 }
```

各 `show` は、定義上、インスタンスを匿名コンストラクターに展開します。その後は整数に関する証明になります。最初の例では、`simp` は `+ 0` を削除し、eta ルールは `⟨v.x, v.y⟩ = v` を閉じます。
:::

::: solution exr:cls-synth-five
```lean
#synth Mul ℤ
#synth LinearOrder ℝ
#synth CommRing ℤ
#synth Fintype Bool
#synth DecidableEq String
```

```text
Int.instMul
Real.linearOrder
Int.instCommRing
Bool.fintype
instDecidableEqString
```

`Int.instMul` は整数の乗算を与え、整数間の各 `*` が使用します。 `Real.linearOrder` は、公理を使用して実数の順序と、任意の 2 つの数値が比較できるという補題を与えます。 `linarith` にはそれが必要です。 `Int.instCommRing` は、`ring` が必要とする `ℤ` の環公理を与えます。 `Bool.fintype` は、`Bool` の値の有限リストを提供し、`decide` はステートメント `∀ b : Bool, ...` に使用します。 `instDecidableEqString` は、`if s = "a" then ... else ...` が必要とする文字列の等価性のテストを行います。
:::

::: solution exr:cls-read-print
(a) データは `One.one`、`Mul.mul`、`NPow.npow` です。他の 5 つのフィールドは証明であり、その型は命題です。 (b) `NPow.npow` にはデフォルトの `npowRecAuto`、繰り返し乗算によるべき乗があり、`npow_zero` と `npow_succ` の 2 つの証明にはデフォルトの `by intros; rfl` があります。 (c) 証明 `mul_assoc`、`one_mul`、および `mul_one`。 `NPow M` のインスタンスは検索によって見つかり、`Monoid` はデフォルトから 1 つを取得します。最後の 2 つの証明は彼らの戦術によって埋められています。 (d) 型は、コア ライブラリの自然数の累乗など、乗算を繰り返すよりも高速な累乗を持つことができます。フィールドを使用すると、その型のインスタンスが独自の関数をフィールドに配置し、2 つの公理によって定義と一致することが確認されます。 @exr:cls-forgetfulのパターンです。
:::

::: solution exr:cls-subtype
```lean
def F4.double (n : ℕ) : {k : ℕ // Even k} := ⟨2 * n, even_two_mul n⟩
#eval (F4.double 21).val
```

```text
42
```

定義 `F4.bad` には `Even 3` の証明が必要で、`decide` は `Decidable (Even 3)` から `false` までのインスタンスを計算します。したがって、この命題は偽であると報告されます。

```text
error: Tactic `decide` proved that the proposition
  Even 3
is false
```
:::

::: solution exr:cls-complex
```lean
@[ext] structure F4.Complex' where
  re : ℝ
  im : ℝ
namespace F4.Complex'
instance : Zero Complex' := ⟨⟨0, 0⟩⟩
instance : One Complex' := ⟨⟨1, 0⟩⟩
instance : Add Complex' := ⟨fun z w => ⟨z.re + w.re, z.im + w.im⟩⟩
instance : Neg Complex' := ⟨fun z => ⟨-z.re, -z.im⟩⟩
instance : Mul Complex' := ⟨fun z w => ⟨z.re * w.re - z.im * w.im, z.re * w.im + z.im * w.re⟩⟩
def i : Complex' := ⟨0, 1⟩
example : i * i = -1 := by
  ext
  · show (0 : ℝ) * 0 - 1 * 1 = -1
    norm_num
  · show (0 : ℝ) * 1 + 1 * 0 = -0
    norm_num
end F4.Complex'
```

`ext` は、属性が作成した補題によって方程式を 2 つの部分に分割します。各 `show` はインスタンスが展開された後の部分を示し、`norm_num` はそれを計算します。
:::

::: solution exr:cls-zmod5
```lean
structure F4.Z5 where
  val : Fin 5
deriving DecidableEq, Fintype
namespace F4.Z5
instance : Mul Z5 := ⟨fun a b => ⟨a.val + b.val⟩⟩
instance : One Z5 := ⟨⟨0⟩⟩
instance : Inv Z5 := ⟨fun a => ⟨-a.val⟩⟩
instance : Group Z5 := Group.ofLeftAxioms (by decide) (by decide) (by decide)
end F4.Z5
#eval ((⟨3⟩ : F4.Z5) * ⟨4⟩).val
```

```text
2
```

各公理は、等価性のテストを伴う有限型に関するステートメント `∀ a b c : Z5, ...` です。インスタンス `Fintype Z5` は 5 つの値のリストを提供し、`DecidableEq Z5` はテストを行うため、ステートメントは決定可能であり、`decide` は結合性の $125$ ケースと他の公理の $5$ ケースをチェックします。 `⟨3⟩`と`⟨4⟩`の積は`Fin 5`の$3 + 4 = 7 = 2$になります。
:::

::: solution exr:cls-push-cast
```lean
example (n : ℕ) : (n : ℝ) * 2 = ((2 * n : ℕ) : ℝ) := by push_cast; ring
example (n : ℕ) : (((n + 1) ^ 2 : ℕ) : ℝ) = (n : ℝ) ^ 2 + 2 * n + 1 := by push_cast; ring
```

`push_cast` は積、和、べき乗のキャストを積、キャストの和とべき乗に変換し、`ring` は残ったものを閉じます。 `((n - 1 : ℕ) : ℝ) = n - 1` の場合、そのような補題はありません。$n = 0$ のステートメントは false であるためです。左側は $0$、右側は $-1$ です。仮説 `h : 1 ≤ n` では、`push_cast [h]` が機能します。
:::

::: solution exr:cls-decidable-pred
`List.filter` は関数を `Bool` に受け取ります。 Lean は、`decide` を使用して述語をそのような関数に変換しますが、これは `Decidable` のインスタンスが見つかった場合に限られます。これがないと、タイプが一致しないと報告されます。

```text
def F4.IsSmall (n : ℕ) : Prop := n < 10
#eval (List.range 15).filter F4.IsSmall
```

```text
error: Application type mismatch: The argument
  F4.IsSmall
has type
  ℕ → Prop
but is expected to have type
  ℕ → Bool
in the application
  List.filter F4.IsSmall
```

インスタンス検索では `F4.IsSmall` の定義が展開されないため、`n < 10` は表示されません。インスタンスは次のように伝えます。

```lean
def F4.IsSmall (n : ℕ) : Prop := n < 10
instance : DecidablePred F4.IsSmall := fun n => inferInstanceAs (Decidable (n < 10))
#eval F4.IsSmall 7
example : F4.IsSmall 7 := by decide
#eval (List.range 15).filter F4.IsSmall
```

```text
true
[0, 1, 2, 3, 4, 5, 6, 7, 8, 9]
```

`inferInstanceAs` は、`Decidable (n < 10)` のインスタンスを検索し、展開後のタイプと同じであるタイプ `Decidable (F4.IsSmall n)` をそれに与えます。
:::

::: solution exr:cls-coefun
```lean
structure F4.Affine where
  a : ℝ
  b : ℝ
instance : CoeFun F4.Affine (fun _ => ℝ → ℝ) := ⟨fun f x => f.a * x + f.b⟩
example : (⟨2, 1⟩ : F4.Affine) 3 = 7 := by
  show (2 : ℝ) * 3 + 1 = 7
  norm_num
set_option pp.coercions false in
#check fun (f : F4.Affine) => f 3
```

```text
fun f => (fun x => f.a * x + f.b) (OfNat.ofNat 3) : F4.Affine → ℝ
```

`CoeFun` の 2 番目の引数は、各値の関数の型を指定します。ここではすべての `ℝ → ℝ` です。インスタンスはプレーン関数であり、`DFunLike.coe` などの射影ではないため、Leanはインスタンスの関数を `3` の前に挿入し、出力で展開します。
:::

::: solution exr:cls-search-fails
2 番目のテーブルには、失敗した目標が保持されます。検索ではルールを試行する前にチェックし、ルールが機能しない場合は目標を追加します。

```go file=examples/F4/instances/fails.go region=fails
// Search finds a derivation of goal. It remembers the goals that fail.
func (s *FailSearcher) Search(goal *Term) (*Node, bool) {
    if s.solved == nil {
        s.solved = map[string]bool{}
        s.failed = map[string]bool{}
    }
    return s.search(goal, 0)
}

func (s *FailSearcher) search(goal *Term, depth int) (*Node, bool) {
    key := goal.String()
    if s.solved[key] {
        return &Node{Goal: goal, Again: true}, true
    }
    if s.failed[key] {
        return nil, false
    }
    if depth > MaxDepth {
        return nil, false
    }
    for _, r := range s.Rules {
        sub := map[string]*Term{}
        if !match(r.Head, goal, sub) {
            continue
        }
        s.Tried++
        node := &Node{Goal: goal, Rule: r.Name}
        ok := true
        for _, need := range r.Needs {
            kid, found := s.search(subst(need, sub), depth+1)
            if !found {
                ok = false
                break
            }
            node.Kids = append(node.Kids, kid)
        }
        if ok {
            s.solved[key] = true
            return node, true
        }
    }
    s.failed[key] = true
    return nil, false
}
```

```go file=examples/F4/instances/fails_test.go region=fails-run
s := &FailSearcher{Searcher: Searcher{Rules: table}}
node, _ := s.Search(C("AddCommMonoid", nat))
node.Print(os.Stdout)
fmt.Println("rules tried:", s.Tried)
```

```text
AddCommMonoid ℕ  by Semiring.toAddCommMonoid
  Semiring ℕ  by CommSemiring.toSemiring
    CommSemiring ℕ  by Nat.instCommSemiring
rules tried: 8
```

検索では、$10$ の代わりに $8$ ルールが試行されるようになりました。`Ring ℕ` への 2 回目の訪問には費用がかからないため、ルール `CommRing.toRing` および `Field.toCommRing` は再試行されません。テスト `TestFailSame` は、6 つの目標について答えが変わらないことを確認します。

はい、できます。サイクルを使用すると、検索は深さの境界までそれを一周し、そこで初めて目標 $G$ に到達します。 $G$ が必要とする目標が境界を下回っている場合、その分岐はカットされ、$G$ には派生がありますが、$G$ は失敗としてマークされます。その後の $G$ の検索は、どの深さであっても失敗します。通常の検索では、$G$ を再度検索するため、このエラーは発生しません。 Lean 4 では、サイクルの深さに制限は必要ありません。開始した目標のテーブルを保持します。ブランチが開始されたゴールに戻ると、再び [@selsam2020] サイクルを繰り返す代わりに、そのゴールの答えを待ちます。
:::

::: solution exr:cls-monoid-class
```lean
class F4.MonoidC (α : Type) where
  op : α → α → α
  e : α
  op_assoc : ∀ a b c, op (op a b) c = op a (op b c)
  e_op : ∀ a, op e a = a
  op_e : ∀ a, op a e = a
instance (β : Type) : F4.MonoidC (List β) where
  op := List.append
  e := []
  op_assoc := List.append_assoc
  e_op := List.nil_append
  op_e := List.append_nil
theorem F4.MonoidC.e_unique {α : Type} [F4.MonoidC α] (f : α) (h : ∀ a, F4.MonoidC.op f a = a) :
    f = F4.MonoidC.e := by
  calc f = F4.MonoidC.op f F4.MonoidC.e := (F4.MonoidC.op_e f).symm
    _ = F4.MonoidC.e := h _
#check F4.MonoidC.e_unique (α := List ℕ)
```

```text
F4.MonoidC.e_unique : ∀ (f : List ℕ), (∀ (a : List ℕ), F4.MonoidC.op f a = a) → f = F4.MonoidC.e
```

その証拠は紙に書かれたものです: $f = f e = e$。これはクラスのフィールドのみを使用するため、各インスタンスに適用され、リストの場合は Lean が独自にインスタンスを見つけます。
:::

::: solution exr:cls-module-q2
```lean
@[instance_reducible]
def F4.myModule : Module ℚ (Fin 2 → ℚ) where
  smul c v := fun i => c * v i
  one_smul v := by funext i; exact one_mul (v i)
  mul_smul c d v := by funext i; exact mul_assoc c d (v i)
  smul_zero c := by funext i; exact mul_zero c
  smul_add c v w := by funext i; exact mul_add c (v i) (w i)
  add_smul c d v := by funext i; exact add_mul c d (v i)
  zero_smul v := by funext i; exact zero_mul (v i)
example : F4.myModule = Pi.Function.module (Fin 2) ℚ ℚ := rfl
```

各公理は関数方程式であるため、`funext` はそれを各 `i` での有理数の方程式に還元します。これは体 `ℚ` の公理です。 2 つの値は `rfl` によって等しくなります。 Mathlib のスカラー倍算は同じ関数 `fun i => c * v i` であり、命題の 2 つの証明は定義上等しいため、証明は等しいです。したがって、インスタンス検索が `Pi.Function.module` によって構築される Mathlib のインスタンスは、エントリごとに操作を行う A1 のモジュールです。
:::

::: solution exr:cls-diamond
```lean
example : (AddCommGroup.toIntModule ℤ) = Semiring.toModule := by rfl
#check (inferInstance : Subsingleton (Module ℤ ℤ))
```

```text
inferInstance : Subsingleton (Module ℤ ℤ)
```

両方のスカラー乗算が `ℤ` の乗算になるため、`rfl` が成り立ちます。計算なし: `ℤ` を超えるモジュールは、$1 \cdot x = x$ なので加算によって修正され、$n > 0$ の $n \cdot x$ は分配法則により $x + \dots + x$、$(-n) \cdot x = -(n \cdot x)$ になります。したがって、1 つの加法グループ上の `ℤ` モジュールの 2 つの構造は同等であり、Mathlib はこれをインスタンス `Subsingleton (Module ℤ M)` として持ちます。これは、定義上の平等ではなく、平等の証明を与えるものであり、Leanには統一するために 2 番目のものが必要です。そのため、`rfl` が動作するようにインスタンスが構築されています。
:::

::: solution exr:cls-bundled
```lean
example (f g : ℝ → ℝ) (hf : IsLinearMap ℝ f) (hg : IsLinearMap ℝ g) :
    IsLinearMap ℝ (fun x => f x + g x) := by
  constructor
  · intro x y
    rw [hf.map_add, hg.map_add]
    ring
  · intro c x
    rw [hf.map_smul, hg.map_smul, smul_add]
example (f g : ℝ →ₗ[ℝ] ℝ) : ℝ →ₗ[ℝ] ℝ := f + g
example (f g : ℝ →ₗ[ℝ] ℝ) (x : ℝ) : (f + g) x = f x + g x := rfl
```

バンドルされていないフォームでは、合計の両方のルールの証明が必要です。バンドルされた形式では、`f + g` はすでに線形マップです。Mathlib には `Add (ℝ →ₗ[ℝ] ℝ)` のインスタンスがあり、2 つのルールの証明はそのインスタンス内にあり、すべてのモジュールに対して 1 回書き込まれます。インスタンスは `f + g` の関数を `fun x => f x + g x` として定義しているため、`x` での合計の値は `rfl` によって保持されます。
:::

::: solution exr:cls-forgetful
各加法可換モノイド `M` は、$n \cdot x = x + \dots + x$ を持つ `ℕ` 上のモジュールです。 `M = ℤ` の場合、`ℕ` 上に 2 番目のモジュールがあります。リング `ℤ` はそれ自体上のモジュールであり、`ℕ` はキャスト $n \cdot x = \uparrow n \cdot x$ を通じて機能します。両方のインスタンスは Mathlib 内にあり、`ℕ` 上のモジュールに関する各補題はそれらのいずれかを満たします。したがって、それらは定義上等しい必要があります。

$n$ での再帰によって倍数が加算から定義されている場合、最初のインスタンスは $x + \dots + x$ を計算し、2 番目のインスタンスは積を計算します。この 2 つは、定義によるものではなく、帰納法による証明によって等価です。フィールド `nsmul` はこれを修正します。 `AddMonoid ℤ` のインスタンスは整数の乗算をフィールドに置き、`ℕ` 上のモジュールはそのフィールドを使用します。この場合、両方のパスで同じ機能が得られます。

```lean
#check @NSMul.nsmul
example (n : ℕ) (x : ℤ) : n • x = n * x := nsmul_eq_mul n x
example : (AddCommMonoid.toNatModule : Module ℕ ℤ) = Semiring.toModule.compHom ℤ (Nat.castRingHom ℤ) := by
  exact Subsingleton.elim _ _
```

```text
@NSMul.nsmul : {M : Type u_1} → [self : NSMul M] → ℕ → M → M
```

最後の例は、`ℕ` を超えるモジュールには 1 つの値があるため、`Subsingleton.elim` に等しい 2 つのインスタンスを示しています。クラスの公理 `nsmul_zero` および `nsmul_succ` は、フィールドの各値を加算の繰り返しと一致させます。これは忘れっぽい継承 [@affeldt2020] です。リングから加法モノイドへの射影は構造を忘れてデータを保持し、新しいものは何も構築しません。 Mathlib は、`zsmul`、`npow`、およびキャスト `natCast` および `intCast` [@mathlib2020] に同じパターンを使用します。
:::

::: solution exr:cls-outparam
```lean
class F4.Container (C : Type) (E : outParam Type) where
  elems : C → List E
instance : F4.Container String Char := ⟨String.toList⟩
#eval F4.Container.elems "abc"
```

```text
['a', 'b', 'c']
```

`outParam` がないと、同じ `#eval` は失敗します。

```text
class F4.Container2 (C : Type) (E : Type) where
  elems : C → List E
instance : F4.Container2 String Char := ⟨String.toList⟩
#eval F4.Container2.elems "abc"
```

```text
error: typeclass instance problem is stuck
  F4.Container2 String ?m.3

Note: Lean will not try to resolve this typeclass instance problem because the second type argument to `F4.Container2` is a metavariable. This argument must be fully determined before Lean will try to resolve the typeclass.

Hint: Adding type annotations and supplying implicit arguments to functions can give Lean more information for typeclass resolution. For example, if you have a variable `x` that you intend to be a `Nat`, but Lean reports it as having an unresolved type like `?m`, replacing `x` with `(x : Nat)` can get typeclass resolution un-stuck.
```

Lean は、引数が出力でない限り、クラスの各引数が判明するまで待機してから検索します。 `outParam` の場合、検索は `E` 不明から始まり、インスタンスによって `Char` に修正されます。これがなければ、結果の型は `(F4.Container2.elems "abc" : List Char)` のように他の場所から取得する必要がありますが、これは機能します。 `HAdd α β γ` においても、同様の理由で和の型 `γ` が出力となります。 `a + b` では、`a` と `b` の型がわかっており、インスタンスは合計の型が何であるかを示します。
:::
