---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:indt-recursor
1. 小規模施設が 3 つあり、建設業者ごとに 1 つずつあります。 `succ` のケースには 1 つの仮説 `motive o` があり、`lim` のケースには 1 つの仮説 `(a : Nat) → motive (f a)` (各分岐の動機の値) があります。
2. `Nat.rec z s (Nat.succ n) ⟶ s n (Nat.rec z s n)`。
:::

::: answer chk:indt-w
1. ラベル `Option α`。`none` には分岐がなく、`some a` に 1 つの分岐があります: $B\,\mathrm{none} = \mathrm{Empty}$ および $B\,(\mathrm{some}\,a) = \mathrm{Unit}$。
2. ツリー $\mathrm{sup}\,\mathrm{zero}\,e$、ラベル `zero` の 1 つの葉。
:::

## ソリューション

::: solution exr:indt-bool-rec
`Bool` にはコンストラクター `false` と `true` があり、引数はありません。そのため、各小さな前提がコンストラクターの動機となります。
```text
Bool.rec : {motive : Bool → Sort u} → motive Bool.false → motive Bool.true → (t : Bool) → motive t
  Bool.rec x y Bool.false ⟶ x
  Bool.rec x y Bool.true ⟶ y
```
動機が `fun _ => A` の場合、タイプは `A → A → Bool → A` で、ι ルールは条件のルールです。`Bool.rec x y b` は `if b then y else x` です。順序に注意してください。Leanの宣言では `false` が最初に来ます。
:::

::: solution exr:indt-iota-tree
`node` の ι ルールは次のようになります。
$$ \mathrm{Tree.rec}\,z\,s\,t \to_\iota s\,\mathrm{leaf}\,7\,\mathrm{leaf}\,(\mathrm{Tree.rec}\,z\,s\,\mathrm{leaf})\,(\mathrm{Tree.rec}\,z\,s\,\mathrm{leaf}), $$
そして、`leaf` の規則に従ってさらに 2 つのステップを実行すると、$s\,\mathrm{leaf}\,7\,\mathrm{leaf}\,z\,z$ が得られます。 3つのステップがあり、@prop:indt-iotaが言うように、$t$には`Tree`の3つのコンストラクター、1つの`node`、2つの`leaf`があります。数値 7 は、`Tree` のコンストラクターではありません。
:::

::: solution exr:indt-which-positive
1. 厳密に正: `T` は引数型の結果であり、バインダー型 `Nat` には `T` がありません。
2. 厳密には正ではありません: `T` は `T → Nat` の矢印の左側にあります。
3. 厳密には正ではありません: `T` はバインダー タイプ `Nat → T` にあります。その位置は 2 つの矢印の左側で正ですが、@def:indt-positive はどのバインダーにも `T` を要求しません。
4. 厳密に正: `Nat` と `Fin n` には `T` がなく、3 番目の引数は `T` です。
5. @def:indt-positive は厳密には正ではありません: `T` は `Prod` の引数内にあります。 `Prod` はその引数を厳密に肯定的な方法で使用するため (第 9 章)、Lean は宣言をネストされた型として受け入れます。

プログラムは同じ判定を出します。2 と 3 の場合は `T occurs to the left of an arrow` が出力され、5 の場合は `T occurs inside an argument of Prod, in Prod T T` が出力されます。
:::

::: solution exr:indt-cases-on
仮説 `casesOn n z s = Nat.rec (motive := motive) z (fun k _ => s k) n` を削除します。次に、`casesOn 0 z s` は `z` まで 1 ι ステップを実行し、`casesOn (k + 1) z s` は `(fun k _ => s k) k (Nat.rec z (fun k _ => s k) k)` まで 1 ι ステップを実行し、`s k` まで 2 β ステップを実行します。前身は`casesOn (motive := fun _ => Nat) n 0 (fun k => k)`です。 `k` の再帰呼び出しは依然として ι ステップによって行われますが、決して使用されないため、遅延戦略では決して計算されません。
:::

::: solution exr:indt-add-mul
テイク
$$ \begin{gathered} \mathit{add} = \lambda m{:}\mathbb{N}.\lambda n{:}\mathbb{N}.R_{\mathbb{N}}\,m\,(\lambda k{:}\mathbb{N}.\lambda r{:}\mathbb{N}.S\,r)\,n, \\ \mathit{mul} = \lambda m{:}\mathbb{N}.\lambda n{:}\mathbb{N}.R_{\mathbb{N}}\,0\,(\lambda k{:}\mathbb{N}.\lambda r{:}\mathbb{N}.\mathit{add}\,r\,m)\,n. \end{gathered} $$
$\mathit{add}\,\underline{m}\,\underline{n}$ の場合、評価者は $R\,\underline{m}\,g\,\underline{n}$ まで 2 つの β ステップを実行します。 $\underline{n}$ の各 $S$ は、$g\,k\,r$ に 1 つの ι ステップと 2 つの β ステップを与え、最後の $0$ は 1 つの ι ステップ、つまり $2n + 2$ β ステップと $n + 1$ ι ステップを与えます。

$\mathit{mul}\,\underline{m}\,\underline{n}$ の場合、最初の 2 つの β ステップの後、$\underline{n}$ の各 $S$ は 1 つの ι ステップ、ケースに 2 つの β ステップを与え、次に $\mathit{add}\,r\,\underline{m}$ と $r$ が再帰項になります。この加算には 2 つの β ステップ、$m$ ι ステップ (それぞれ 2 つの β ステップ)、および $r$ を返す $0$ での 1 つの ι ステップが必要です。 $\underline{n}$ の最後の $0$ は 1 ι ステップを与えます。したがって、$2 + n(2m + 4)$ β ステップと $n(m + 2) + 1$ ι ステップがあります。 `ExampleNormalize_counts` プリント

```text
add 2 3  : N = 5     8 β   4 ι
add 3 2  : N = 5     6 β   3 ι
mul 2 3  : N = 6    26 β  13 ι
mul 3 2  : N = 6    22 β  11 ι
```

公式が言うように。外部再帰の各ステップは $\underline{m}$ で $\mathit{add}$ を実行するため、$\mathit{mul}$ のステップは $m n$ とともに増加します。
:::

::: solution exr:indt-tree-rec
`size` と `mirror` の動機はツリーに依存しません。証明では動機 `fun t => size (mirror t) = size t` が使用され、`node` の場合には 2 つの帰納仮説が得られます。

```lean
noncomputable def Tree.size {α : Type} (t : Tree α) : Nat :=
  Tree.rec (motive := fun _ => Nat) 0 (fun _ _ _ sl sr => sl + sr + 1) t
noncomputable def Tree.mirror {α : Type} (t : Tree α) : Tree α :=
  Tree.rec (motive := fun _ => Tree α) Tree.leaf (fun _ a _ ml mr => Tree.node mr a ml) t
theorem size_mirror {α : Type} (t : Tree α) : Tree.size (Tree.mirror t) = Tree.size t :=
  Tree.rec (motive := fun t => Tree.size (Tree.mirror t) = Tree.size t) rfl
    (fun l _ r hl hr => by
      show Tree.size (Tree.mirror r) + Tree.size (Tree.mirror l) + 1 = Tree.size l + Tree.size r + 1
      rw [hl, hr]; omega) t
```

`leaf` では、両側が ι ステップで `0` に減少するため、`rfl` が事実であることを証明します。 `node l a r` では、ι ステップによって目標が `show` 以降の目標に変わり、仮説 `hl` と `hr` および加算の可換性によって目標が完了します。
:::

::: solution exr:indt-nat-w-bool
1. $e : \mathrm{Empty} \to N$ を空の型、$\mathrm{zero} = \mathrm{sup}\,\mathrm{false}\,e$ および $\mathrm{succ}\,w = \mathrm{sup}\,\mathrm{true}\,(\lambda \_.\,w)$ からの関数とします。 $\mathit{dbl} = \mathrm{W.rec}\,s$ のケース $s : (a : \mathrm{Bool}) \to (B\,a \to N) \to (B\,a \to N) \to N$ は、$\lambda a.\,(B\,a \to N) \to (B\,a \to N) \to N$ をモチーフとした `Bool.rec` による、レーベル $s\,\mathrm{false}\,f\,h = \mathrm{zero}$ および $s\,\mathrm{true}\,f\,h = \mathrm{succ}\,(\mathrm{succ}\,(h\,()))$ のケース分析です。次に、$\mathit{dbl}\,(\mathrm{succ}\,w) \to_\iota s\,\mathrm{true}\,(\lambda \_.\,w)\,(\lambda b.\,\mathit{dbl}\,w)$ は $\mathrm{succ}\,(\mathrm{succ}\,(\mathit{dbl}\,w))$ に減少し、$\mathit{dbl}\,\mathrm{zero}$ は $\mathrm{zero}$ に減少します。
2. $\mathit{dbl}\,(\mathrm{succ}\,\mathrm{zero})$ は、$\mathrm{W}$ の ι ステップの 1 つ、`Bool` と β ステップの 1 つによって $\mathrm{succ}\,(\mathrm{succ}\,(\mathit{dbl}\,\mathrm{zero}))$ に減少し、さらにそれぞれ 1 つずつ減少して $\mathrm{succ}\,(\mathrm{succ}\,\mathrm{zero})$ になります。
3. `false` の場合は $f$ を参照しないため、すべての $f$ に対して $\mathit{dbl}\,(\mathrm{sup}\,\mathrm{false}\,f) \to_\iota s\,\mathrm{false}\,f\,(\dots) \to \mathrm{zero}$。しかし、$\mathrm{sup}\,\mathrm{false}\,f = \mathrm{sup}\,\mathrm{false}\,e$ は $f = e$ を要求し、@prop:indt-nat-w の証明のように、`Empty` のうちの 2 つの関数は関数拡張性によってのみ同等です。変数 $f$ の場合、項 $\mathrm{sup}\,\mathrm{false}\,f$ と $\mathrm{sup}\,\mathrm{false}\,e$ は別個の正規形であるため、定義上は等しくありません。したがって、$\mathit{dbl}$ はツリーを区別できませんが、それらの方程式には証明が必要であり、関数の拡張性によって証明が得られます。
:::

::: solution exr:indt-ev
1. 動機はインデックスを使用します。
```text
Ev.rec : {motive : (a : Nat) → Ev a → Prop} → motive 0 Ev.zero → ((n : Nat) → (h : Ev n) → motive n h → motive (n + 2) (Ev.add_two n h)) → {a : Nat} → (t : Ev a) → motive a t
```
2 と 3。最初に、`add_two` の場合は、$n = k + k$ を $n + 2 = (k + 1) + (k + 1)$ に変換します。 2 番目の場合、動機 `fun n _ => n ≠ 1 ∧ n ≠ 3` は 0 に保持され、$n \ne 1$ から $n + 2 \ne 3$ が続きます。

```lean
theorem Ev.half {n : Nat} (h : Ev n) : ∃ k, n = k + k :=
  Ev.rec (motive := fun n _ => ∃ k, n = k + k) ⟨0, rfl⟩
    (fun n _ ⟨k, hk⟩ => ⟨k + 1, by omega⟩) h
theorem not_ev_three : ¬ Ev 3 := fun h =>
  (Ev.rec (motive := fun n _ => n ≠ 1 ∧ n ≠ 3) ⟨by decide, by decide⟩
    (fun n _ ⟨h1, _⟩ => ⟨by omega, by omega⟩) h).2 rfl
```

動機 `fun n _ => n ≠ 3` だけでは失敗します。`add_two 1 h` のケースには $1 \ne 3 \to 3 \ne 3$ が必要です。
:::

::: solution exr:indt-sigma
動機が $\lambda \_.\,\alpha$ なら、$\mathrm{fst} = \lambda s.\,\mathrm{Sigma.rec}\,(\lambda a\,b.\,a)\,s$ にしましょう。動機が $\lambda s.\,\beta\,(\mathrm{fst}\,s)$ なら、$\mathrm{snd} = \lambda s.\,\mathrm{Sigma.rec}\,(\lambda a\,b.\,b)\,s$ にしましょう。リカーサは、タイプ $(a : \alpha) \to (b : \beta\,a) \to \beta\,(\mathrm{fst}\,(\mathrm{mk}\,a\,b))$ のケースを要求します。 $\lambda a\,b.\,b$ のタイプは $(a : \alpha) \to \beta\,a \to \beta\,a$ であり、@prop:indt-projection と $m = 2$ の証明のように、この 2 つは $\mathrm{fst}\,(\mathrm{mk}\,a\,b) \to_\iota a$ であるという理由だけで一致します。Leanでは:

```lean
noncomputable def fst' {α : Type} {β : α → Type} (s : Sigma β) : α :=
  Sigma.rec (motive := fun _ => α) (fun a _ => a) s
noncomputable def snd' {α : Type} {β : α → Type} (s : Sigma β) : β (fst' s) :=
  Sigma.rec (motive := fun s => β (fst' s)) (fun _ b => b) s
```
:::

::: solution exr:indt-acc-nat
0 では、$m < 0$ はありません。 $n + 1$ では、$m < n + 1$ にします。 `Acc (· < ·) m` を表示するには、`Acc.intro` を適用して $k < m$ を取得します。次に $k < n$、$n$ での仮説から `Acc (· < ·) k` が得られます。 $n + 1$ での動機は、$n$ での主張を示しています。

```lean
theorem acc_lt (n : Nat) : Acc (· < ·) n :=
  Nat.rec (motive := fun n => ∀ m, m < n → Acc (· < ·) m)
    (fun m h => absurd h (Nat.not_lt_zero m))
    (fun n ih m h => Acc.intro m fun k hk => ih k (by omega)) (n + 1) n (Nat.lt_succ_self n)
```

動機 `fun n => Acc (· < ·) n` 自体は機能しません。$n + 1$ のケースでは、$k < n + 1$ ごとに `Acc` が必要ですが、仮説では $n$ でのみそれが得られます。
:::

::: solution exr:indt-compute
`indt -all` は 12 個の宣言を受け入れ、@sec:indt-positivity のメッセージを含む `D`、`Bad`、`P`、および `Rose` を拒否します。 Lean と Mathlib はすでに他の用途に `Tree`、`Ord`、`Fin` という名前を使用しているため、独自の名前空間で `Tree`、`Ord`、`Vec`、`Fin`、および `Point` を宣言します。次に、これらと、`Nat`、`Bool`、および `List` について、`set_option pp.fieldNotation false` では、Lean は次の表記の点まで同じタイプを出力します。

1. Mathlib を開いた状態で、Lean は `ℕ` を `Nat` に書き込みます。ユニバース レベルには `u_1` および `u_2` という名前が付けられます。コアの `List` はすべてのユニバースで定義されているため、その `List` は `α : Type u_2` を受け取ります。
2. Lean はコンストラクターを独自の表記法 (`Point.mk x y` の場合は `false`、`true`、`[]`、`head :: tail`、および `{ x := x, y := y }`) で出力します。同じタイプのバインダーを `(x y : ℕ)` としてグループ化します。
3. `Empty.rec` の動機は明らかです。どのケースでも解決できないためです。
4. 型が `Prop` にある `Ev` および `Acc` の場合、Leanは Π 型を `∀` で書き込み、結果の証明を `⋯` として非表示にします。
5. Leanの `Acc.rec` の動機は、`Prop` ではなく、`Sort u_1` にあります。`Acc` はあらゆる種類に消去される可能性があり、これについては第 10 章で説明されています。 Lean の `Acc` も `α : Sort u_2` を受け取り、プログラムが `Acc α r y` と書き込む場所に `Acc r y` を書き込みます。
6. Leanの`WType.rec`は`W.rec`と同じ形状で、`W.mk`は`WType.mk`となります。

いずれの違いもルールの違いではありません。
:::

::: solution exr:indt-lean-wtype
`WType.elim` の場合は、ラベルと分岐の値を依存ペアとして受け取ります。

```lean
def TreeB (α : Type) : Option α → Type
  | none => Empty
  | some _ => Bool
abbrev WTree (α : Type) := WType (TreeB α)
def WTree.leaf {α : Type} : WTree α := ⟨none, Empty.elim⟩
def WTree.node {α : Type} (l : WTree α) (a : α) (r : WTree α) : WTree α :=
  ⟨some a, fun b : Bool => cond b r l⟩

def WTree.size {α : Type} : WTree α → Nat :=
  WType.elim Nat fun
    | ⟨none, _⟩ => 0
    | ⟨some _, f⟩ => f false + f true + 1
theorem WTree.size_node {α : Type} (l : WTree α) (a : α) (r : WTree α) :
    WTree.size (WTree.node l a r) = WTree.size l + WTree.size r + 1 := rfl
example : WTree.size (WTree.node WTree.leaf 5 (WTree.node WTree.leaf 6 WTree.leaf)) = 2 := rfl

#check @WType.equivSigma  -- {α : Type u_1} → (β : α → Type u_2) → WType β ≃ (a : α) × (β a → WType β)
example {α : Type} {β : α → Type} (a : α) (f : β a → WType β) :
    (WType.equivSigma β).symm ⟨a, f⟩ = WType.mk a f := rfl
```

`WType.elim` は構造的再帰によって定義され、ι ステップによって両側が削減されるため、`node` の方程式は `rfl` によって成り立ちます。等価性は、ツリーからそのラベルとそのブランチに進み、`WType.mk` に戻ります。両方の方向は ι ステップであるため、その逆は `WType.mk` × `rfl` です。
:::

::: solution exr:indt-family-rec-type
ファミリの場合、コンストラクターの型は $c : (\vec{a} : \vec{A}) \to T\,\vec{p}\,\vec{e}$ で、再帰引数の型は $A_l = (\vec{y} : \vec{B}) \to T\,\vec{p}\,\vec{\imath}_l$ です。その小前提は、
$$ M_c = (\vec{a} : \vec{A}) \to H_{l_1} \to \cdots \to H_{l_q} \to \mathrm{motive}\,\vec{e}\,(c\,\vec{a}), \qquad H_l = (\vec{y} : \vec{B}) \to \mathrm{motive}\,\vec{\imath}_l\,(a_l\,\vec{y}), $$
リカーサーは $\{\vec{\imath}\} \to (t : T\,\vec{p}\,\vec{\imath}) \to \mathrm{motive}\,\vec{\imath}\,t$ で終わります。 ι ルールは $T.\mathrm{rec}\,\vec{f}\,\{\vec{e}\}\,(c_j\,\vec{a}) \to f_j\,\vec{a}\,\vec{h}$ で、$h_l = \lambda \vec{y}.\,T.\mathrm{rec}\,\vec{f}\,\{\vec{\imath}_l\}\,(a_l\,\vec{y})$ です。

左側に型がある場合、$c_j\,\vec{a} : T\,\vec{p}\,\vec{e}$ となるため、暗黙的なインデックスは $\vec{e}$ となり、左側の型は $\mathrm{motive}\,\vec{e}\,(c_j\,\vec{a})$ になります。右側では、$f_j\,\vec{a}$ のタイプは $H_{l_1} \to \cdots \to \mathrm{motive}\,\vec{e}\,(c_j\,\vec{a})$ です。 $\vec{y} : \vec{B}$ では、用語 $a_l\,\vec{y}$ のタイプは $T\,\vec{p}\,\vec{\imath}_l$ であるため、インデックス $\vec{\imath}_l$ のリカーサーが適用され、$h_l : H_l$ になります。証拠は、インデックスが引き継がれた @thm:indt-recursor-type です。

`Vec` の場合、ステップは `Vec.rec nil cons {n + 1} (Vec.cons a v) ⟶ cons a v (Vec.rec nil cons {n} v)` で、`v : Vec α n` になります。左側は`motive (n + 1) (Vec.cons a v)`というタイプです。右側では、`cons : (a : α) → {n : Nat} → (v : Vec α n) → motive n v → motive (n + 1) (Vec.cons a v)` は `a`、`v`、仮説 `Vec.rec nil cons v : motive n v` を取得するため、右側も同じ型になります。
:::

::: solution exr:indt-negative-bool
$d = \lambda e.\,\mathrm{not}\,(\mathrm{unmk}\,e\,e) : E \to \mathrm{Bool}$ と $b = d\,(\mathrm{mk}\,d)$ とします。それから
$$ b \to_\beta \mathrm{not}\,(\mathrm{unmk}\,(\mathrm{mk}\,d)\,(\mathrm{mk}\,d)) \to \mathrm{not}\,(d\,(\mathrm{mk}\,d)) = \mathrm{not}\,b, $$
したがって、再帰性により $b = \mathrm{not}\,b$ が成り立ちます。ブール値 $x$、$x \ne \mathrm{not}\,x$ のケース分析による: ケースは $\mathrm{true} \ne \mathrm{false}$ と $\mathrm{false} \ne \mathrm{true}$ であり、コンストラクターが異なるため当てはまります。 $x = b$ を使用すると、`False` になります。議論はカントールのものです。$\mathrm{mk}$ は、左逆を使用した $E \to \mathrm{Bool}$ から $E$ へのマップになります。必要なのは、暗黙的な並べ替えではなく、異なる 2 つの値を持つ型だけです。また、$b$ という用語には、@thm:indt-negative のパート 1 のように正規形がありません。プログラムは `E occurs to the left of an arrow, in E` で宣言を拒否します。
:::

::: solution exr:indt-w-initial-list
$C$ 上の $X \mapsto 1 + \alpha \times X$ の代数は、値 $c_0 : C$ と関数 $c_1 : \alpha \to C \to C$ です。 $h = \mathrm{List.rec}\,c_0\,(\lambda x\,t\,r.\,c_1\,x\,r)$、右折します。 ι ルールでは、定義により $h\,[\,] \equiv c_0$ および $h\,(x :: t) \equiv c_1\,x\,(h\,t)$ が与えられます。 $k$ が同じ 2 つの方程式を満たすようにし、$k\,l = h\,l$ を `List.rec` によって `Prop` に証明します。 $[\,]$ では、両側が $c_0$ に等しくなります。 $x :: t$ での仮説は $k\,t = h\,t$ であり、
$$ k\,(x :: t) = c_1\,x\,(k\,t) = c_1\,x\,(h\,t) = h\,(x :: t). $$
中間のステップでは、関数ではなく値を書き換えます。 W タイプのリストでは、`some x` の分岐が関数 $\mathrm{Unit} \to \mathrm{W}$ を形成し、そのステップは関数拡張性が必要な $k \circ f = h \circ f$ です。 `List` は、`List α` 自体の型の引数として末尾を持ち、$r = 0$ を持ちます。
:::

::: solution exr:indt-compile-alt
動機 `fun _ => Int` を考えると、`List.below` の $b_{x :: t} = \langle g\,t, b_t \rangle$ となります。 $F$ をケース分析とします。
$$ F\,[\,]\,b = 0, \qquad F\,[a]\,b = a, \qquad F\,(a :: c :: l)\,b = a - c + b.2.1. $$
$b$ のタイプはリストによって異なります。最後のケースでは、$b : \mathrm{List.below}\,(a :: c :: l)$ は ι ステップで、$\langle v, \langle w, b' \rangle \rangle$ と $v$ の値 ($c :: l$ の値) および $w$ の値 ($l$ の値) のタイプに展開されます。 @prop:indt-compile、$g\,l \equiv F\,l\,b_l$、つまり$g\,[\,] \equiv 0$、$g\,[a] \equiv a$、$g\,(a :: c :: l) \equiv a - c + (b_{a :: c :: l}).2.1 = a - c + g\,l$により、`alt`の方程式になります。 $l = [5, 3, 2]$、$b_l = \langle g\,[3, 2], \langle g\,[2], \langle g\,[\,], () \rangle \rangle \rangle$、$g\,[5, 3, 2] \equiv 5 - 3 + g\,[2] \equiv 2 + 2 = 4$用。
:::

::: solution exr:indt-dybjer1994
編成ルールは$T : I \to \mathrm{Type}$です。コンストラクターには次の型があります
$$ c : (\vec{a} : \vec{A}) \to \big((\vec{y} : \vec{B}_1) \to T\,(e_1(\vec{a}, \vec{y}))\big) \to \cdots \to \big((\vec{y} : \vec{B}_q) \to T\,(e_q(\vec{a}, \vec{y}))\big) \to T\,(e_0(\vec{a})), $$
ここで、$T$ は、$\vec{A}$、$\vec{B}_l$、または $e_l$ には発生しません。再帰引数には $u_1, \dots, u_q$ と記述します。消去ルールは動機 $C : (i : I) \to T\,i \to \mathrm{Type}$ と各コンストラクターのケースを取ります。
$$ (\vec{a} : \vec{A}) \to (\vec{u}) \to \big((\vec{y} : \vec{B}_1) \to C\,(e_1(\vec{a}, \vec{y}))\,(u_1\,\vec{y})\big) \to \cdots \to C\,(e_0(\vec{a}))\,(c\,\vec{a}\,\vec{u}), $$
そして$\mathrm{rec} : (i : I) \to (t : T\,i) \to C\,i\,t$を与えます。等価ルールは$\mathrm{rec}\,(e_0(\vec{a}))\,(c\,\vec{a}\,\vec{u}) = f_c\,\vec{a}\,\vec{u}\,(\lambda \vec{y}.\,\mathrm{rec}\,(e_l(\vec{a}, \vec{y}))\,(u_l\,\vec{y}))_l$で、@exr:indt-family-rec-typeの引数で型を保持します。ここでは、Dybjer のスキームと同様に、非再帰引数が最初に来ます。

`Vec α`、$I = \mathbb{N}$ の場合: `nil` には引数がなく、$e_0 = 0$ があり、`cons` には $\vec{a} = (a, n)$、1 つの $u : T\,n$、および $e_0 = n + 1$ があります。 `Fin`の場合、`zero`には$\vec{a} = (n)$と$e_0 = n + 1$があり、`succ`には$\vec{a} = (n)$、$u : T\,n$、$e_0 = n + 1$があります。 `Ev`の場合、`zero`には$e_0 = 0$があり、`add_two`には$\vec{a} = (n)$、$u : T\,n$、$e_0 = n + 2$があります。

インデックス $e_l$ は、$\vec{a}$ と $\vec{y}$ のみを使用できます。 2 番目のインデックスが再帰引数 $u$ を使用する $c : (u : T\,0) \to T\,(\mathit{size}\,u) \to T\,1$ などのコンストラクターには、$T$ と一緒に定義され、スキームの外側にある関数 $\mathit{size}$ が $T$ に必要です。
:::

::: solution exr:indt-paulinmohring1993
$a : A$ にしましょう。 `Type` の動機 $\lambda \_.\,\mathrm{Bool}$ を使用して、$f = \mathrm{Or.rec}\,(\lambda \_.\,\mathrm{true})\,(\lambda \_.\,\mathrm{false}) : A \vee A \to \mathrm{Bool}$ を定義します。 ι ルールにより、$f\,(\mathrm{Or.inl}\,a) \equiv \mathrm{true}$ と $f\,(\mathrm{Or.inr}\,a) \equiv \mathrm{false}$ が得られます。項 $\mathrm{Or.inl}\,a$ と $\mathrm{Or.inr}\,a$ は同じ命題 $A \vee A$ の証明であるため、証明の無関係により等しく、合同により $\mathrm{true} = f\,(\mathrm{Or.inl}\,a) = f\,(\mathrm{Or.inr}\,a) = \mathrm{false}$ が得られ、`False` が証明されます。証明の無関連性が定義的等価性の規則であるLeanと、それが公理として追加される可能性がある Coq は両方とも、`Type` を動機として `Or.rec` を拒否します。

問題は、$f$ の値によって 2 つの証明が区別されることです。帰納的命題は、どの関数もそれを行うことができない場合、つまりコンストラクターを持たない場合、または引数がすべて証明であるか結果型のインデックスに現れる 1 つのコンストラクターを持っている場合に、`Type` に消去される可能性があります。 `False`、`True`、`And`、`Eq`、`Acc`がこれに該当します。第 10 章にはルールが記載されています。
:::
