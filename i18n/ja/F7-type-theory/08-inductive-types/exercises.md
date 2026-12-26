---
title: 演習
---

::: exercise exr:indt-bool-rec {level=1}
`Bool.rec` の型とその 2 つの ι ルールを @def:indt-recursor で記述します。動機 `fun _ => A` でそれが条件であることを示します。
:::

::: exercise exr:indt-iota-tree {level=1}
`t = Tree.node Tree.leaf 7 Tree.leaf` にしましょう。 `Tree.rec z s t` の 1 ι ステップ後の項と、ι ステップが到達するリカーサなしの項を書きます。ステップ数は@prop:indt-iotaと一致していますか？
:::

::: exercise exr:indt-which-positive {level=1}
`T` のコンストラクターのうち、厳密に正であるものはどれですか?そうでないものごとに、悪い出来事に名前を付けます。

1. `c : (Nat → T) → T`
2. `c : (T → Nat) → T`
3. `c : ((Nat → T) → Nat) → T`
4. `c : (n : Nat) → Fin n → T → T`
5. `c : Prod T T → T`
:::

::: exercise exr:indt-cases-on {level=1}
`Nat.rec` から `casesOn : {motive : Nat → Sort u} → (n : Nat) → motive 0 → ((k : Nat) → motive (k + 1)) → motive n` を定義し、その 2 つの ι ルールを確認します。これを使用して先行者を定義します。
:::

::: exercise exr:indt-add-mul {level=2}
@sec:indt-system-t の $\mathit{pred}$ と同様に、2 番目の引数で再帰するシステム T の項 $\mathit{add}$ および $\mathit{mul}$ として加算と乗算を記述します。 `examples/F7/indt` の評価者が $\mathit{add}\,\underline{m}\,\underline{n}$ および $\mathit{mul}\,\underline{m}\,\underline{n}$ に対して実行する β ステップと ι ステップを、$m$ および $n$ の関数としてカウントし、`indt -t` と比較します。
:::

::: exercise exr:indt-tree-rec {level=2}
`Tree.rec` を使用して、ノード数 `size : Tree α → Nat` と、各ノードで 2 つのサブツリーを交換するミラー イメージ `mirror : Tree α → Tree α` を定義します。 `size (mirror t) = size t` を `Tree.rec` で `Prop` に証明します。
:::

::: exercise exr:indt-nat-w-bool {level=2}
$A = \mathrm{Bool}$、$B\,\mathrm{false} = \mathrm{Empty}$、$B\,\mathrm{true} = \mathrm{Unit}$、$N = \mathrm{W}_{a : A}\,B\,a$ とします。

1. $\mathrm{zero}, \mathrm{succ}$ を定義し、$\mathrm{W.rec}$ によって関数 $\mathit{dbl} : N \to N$ を $\mathit{dbl}\,\mathrm{zero} = \mathrm{zero}$ および $\mathit{dbl}\,(\mathrm{succ}\,w) = \mathrm{succ}\,(\mathrm{succ}\,(\mathit{dbl}\,w))$ とともに定義します。
2. $\mathit{dbl}\,(\mathrm{succ}\,\mathrm{zero})$ を ι ステップで計算します。
3. $\mathit{dbl}\,(\mathrm{sup}\,\mathrm{false}\,f)$ と $\mathrm{zero}$ はすべての $f : \mathrm{Empty} \to N$ に対して定義上等しいが、$\mathrm{sup}\,\mathrm{false}\,f$ と $\mathrm{zero}$ はそうでないこと、および関数の拡張性によりそれらが等しいことが証明されることを示します。
:::

::: exercise exr:indt-ev {level=2}
@sec:indt-families のファミリー `Ev` の場合:

1. レシピで`Ev.rec`の型をインデックス付きで記述します。
2. `Ev n → ∃ k, n = k + k` を `Ev.rec` で証明します。
3. `¬ Ev 3` を `Ev.rec` とインデックス 3 で失敗する動機で証明します。
:::

::: exercise exr:indt-sigma {level=2}
依存ペア `Sigma β` (`β : α → Type` の場合) には、コンストラクター `mk : (a : α) → β a → Sigma β` が 1 つあります。 @prop:indt-projection でその射影を定義し、それぞれの動機を書き、2 番目の射影が型を持つために最初の射影の ι ルールが必要な理由を述べます。
:::

::: exercise exr:indt-acc-nat {level=2}
`∀ n : Nat, Acc (· < ·) n` を `Nat.rec` で証明します。モチーフは`fun n => ∀ m, m < n → Acc (· < ·) m`を使用します。
:::

::: exercise exr:indt-compute {level=2 compute=true}
`indt -all` を実行すると、`Chapter` の 16 個の宣言がチェックされ、適切なそれぞれのリカーサーと ι ルールが出力されます。各リカーサー タイプと Lean の `#check @T.rec` の出力を比較し、それぞれの違いを説明します。
:::

::: exercise exr:indt-lean-wtype {level=2 lean=true}
@sec:indt-w-typesの二分木`WTree α`に対し、`WType.elim`でノード数の`WTree.size : WTree α → Nat`を定義します。 `WTree.size (WTree.node l a r) = WTree.size l + WTree.size r + 1` を `rfl` で証明し、@fig:indt-w-tree のツリーのサイズを計算します。次に、`#check @WType.equivSigma` を読み取り、その逆により `⟨a, f⟩` が `WType.mk a f` に送信されることを証明します。
:::

::: lean exr:indt-lean-wtype
:::

::: exercise exr:indt-family-rec-type {level=3}
@thm:indt-recursor-type を @def:indt-family の帰納族に拡張します。インデックスを使用してコンストラクターの小前提を記述し、各 ι ルールが型を保持することを示します。 `Vec.rec` のステップを `Vec.cons a v` で完全に確認してください。
:::

::: exercise exr:indt-negative-bool {level=3}
`E` に 1 つのコンストラクター `mk : (E → Bool) → E` があり、`unmk : E → E → Bool` がそのケース分析であり、ステップ `unmk (mk f) → f` があるものとします。 `False` が続くことを証明してください。 `E` は `Type` 内に存在することに注意してください。
:::

::: exercise exr:indt-w-initial-list {level=3}
関手 $X \mapsto 1 + \alpha \times X$ を使用して `List α` の @thm:indt-w-initial を述べ、`List.rec` で証明します。ここで、一意性には機能拡張性が必要ないことを示します。
:::

::: exercise exr:indt-compile-alt {level=3}
@sec:indt-compile の `alt` を手動でコンパイルします。@prop:indt-compile と同様に `motive` と `F` を与え、$g$ が `alt` の方程式を満たすようにし、$b_l$ から $g\,[5, 3, 2]$ を計算します。
:::

::: exercise exr:indt-dybjer1994 {level=4 source=dybjer1994}
Dybjer は、帰納家族のための規則のスキームを示します。これを $I$ 型の 1 つのインデックスに対して記述します。コンストラクターは非再帰引数 $\vec{a}$ と再帰引数 $(\vec{y} : \vec{B}) \to T\,(e(\vec{a}, \vec{y}))$ を受け取り、$T\,(e_0(\vec{a}))$ を返します。消去規則と等価規則を読み、`Vec`、`Fin`、および `Ev` が適合することを確認し、インデックスが再帰引数を使用できない理由を説明します。
:::

::: exercise exr:indt-paulinmohring1993 {level=4 source=paulinmohring1993}
帰納的構文の微積分では、2 つの構成子を持つ帰納的命題は命題にのみ消去されます。理由を示します。`Or` のエリミネータを `Type` に使用し、`f : A ∨ A → Bool` を `f (Or.inl a) = true` および `f (Or.inr a) = false` で定義し、証明の無関連性を使用して `A` の証明から `False` を証明します。この欠陥がなければ、どの帰納的命題が `Type` に消去されますか?
:::
