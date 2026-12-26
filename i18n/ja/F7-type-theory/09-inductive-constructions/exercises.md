---
title: 演習
---

::: exercise exr:cic-which-rule {level=1}
章の環境では、@def:cic-judgementによる各判定の導出を記述し、各ノードでのルール名を付けます。

1. $\mathcal{E}; \cdot \vdash \mathrm{Nat.succ}\,\mathrm{Nat.zero} : \mathrm{Nat}$
2. $\mathcal{E}; \cdot \vdash \lambda x{:}\mathrm{Nat}.\,x : \mathrm{Nat} \to \mathrm{Nat}$
3. $\mathcal{E}; \cdot \vdash \Pi A{:}\mathrm{Prop}.\,A : \mathrm{Prop}$
:::

::: exercise exr:cic-delta-step {level=1}
`double` の定義は $\lambda (n : \mathrm{Nat}).\,\mathrm{Nat.add}\,n\,n$ です。そのδステップと、$\mathrm{double}\,1$ を弱い頭部正規形に変えるステップを書きます。次に、番号 $2$ までのステップを終了し、ステップの名前を `cic -conv 'double 1' -with 2` の出力と比較します。
:::

::: exercise exr:cic-is-nested {level=1}
各宣言について、@def:cic-nested の意味でネストされているかどうか、ネストされている場合は許容されるかどうかを示します。

1. `inductive Tm | var : Nat → Tm | app : Tm → List Tm → Tm`
2. `inductive T | mk : (Nat → T) → T`
3. `inductive T | mk : List Nat → T → T`
4. `inductive T | mk : Option T → T`
5. `inductive T | mk : (List T → Nat) → T`
:::

::: exercise exr:cic-universe-check {level=1}
これらの宣言のうち、@def:cic-inductive の条件 5 を満たすものはどれですか?

1. `inductive Box : Type 1 | mk : Type → Box`
2. `inductive P : Prop | mk : Type → P`
3. `inductive S : Type | mk : (α : Type) → α → S`
4. `inductive Wrap (α : Type 1) : Type 1 | mk : α → Wrap α`
:::

::: exercise exr:cic-even-odd {level=2}
@sec:cic-inductives の `Even` と `Odd` を、インデックス `n` を保持した @prop:cic-mutual のように、3 つのコンストラクターを持つ 1 つのファミリー `EO : Bool → Nat → Prop` として書き込みます。 `Even n` を `EO true n` として、`Odd n` を `EO false n` として定義し、コンストラクターで `Even 2` を証明し、`EO.rec` の型を記述します。Leanの `Even.rec` の 2 つの動機はどの部分に与えられますか?
:::

::: exercise exr:cic-rose-rec {level=2}
@sec:cic-inductives が出力するリカーサー `Rose.rec` を使用して、両方の動機が `fun _ => Nat` に等しい、ノード数 `size : Rose → Nat` を定義します。 `size (Rose.node [Rose.node [], Rose.node []])` を ι ステップで計算し、その結果を `rfl` による Lean で確認します。
:::

::: exercise exr:cic-four-reductions {level=2}
それを手で示してください
$$ \mathcal{E}; \cdot \vdash \mathrm{Eq.refl}\,(\mathrm{Nat} \to \mathrm{Nat})\,\mathrm{Nat.succ} : \mathrm{Eq}\,(\mathrm{Nat} \to \mathrm{Nat})\,\mathrm{Nat.succ}\,(\lambda x{:}\mathrm{Nat}.\,\mathrm{Nat.add}\,x\,1), $$
変換の各ステップに名前を付けます。 @alg:cic-defeq は 4 種類の @def:cic-judgement のうちどれをどの順序で使用しますか?
:::

::: exercise exr:cic-guard-fail {level=2}
これらの固定点のうち、@def:cic-guard のガード条件を満たすものはどれですか?失敗した呼び出しごとに、失敗した呼び出しに名前を付けます。

1. `fix half (n : nat) : nat := match n with O => O | S O => O | S (S k) => S (half k) end`
2. `fix f (n : nat) : nat := match n with O => O | S k => f (pred (S k)) end`
3. `fix g (n m : nat) {struct n} : nat := match n with O => m | S k => g k (S m) end`
4. `fix loop (n : nat) : nat := loop n`

項目 2 の固定点は各入力で終了しますか?
:::

::: exercise exr:cic-imax {level=2}
@def:cic-judgementのΠのルールで各型のソートを求めます。

1. $\Pi A{:}\mathrm{Type}.\,A \to A$
2. $\Pi P{:}\mathrm{Prop}.\,P \to P$
3. $\Pi n{:}\mathrm{Nat}.\,\mathrm{Eq}\,\mathrm{Nat}\,n\,n$
4. $\mathrm{Nat} \to \mathrm{Prop}$
5. $\Pi \alpha{:}\mathrm{Type}\,1.\,\alpha \to \mathrm{Prop}$

$\mathrm{imax}$ を $\max$ に置き換えると、どの答えが変わりますか?
:::

::: exercise exr:cic-lazy-delta {level=2}
この章の環境に定義 $\mathrm{quad} := \lambda (n : \mathrm{Nat}).\,\mathrm{double}\,(\mathrm{double}\,n)$ を追加します。 `Nat.add`、`double`、`quad`の高さを与えてください。 $\mathrm{quad}\,1 \equiv \mathrm{double}\,(\mathrm{double}\,1)$ と $\mathrm{double}\,(\mathrm{double}\,1) \equiv \mathrm{Nat.add}\,(\mathrm{double}\,1)\,(\mathrm{double}\,1)$ の @alg:cic-defeq に倣って手順を書きます。 $\mathrm{quad}\,1 \equiv 4$ では、カーネルは 32 のステップを実行します。なぜ遅延δリダクションではそこでステップを節約できないのでしょうか?
:::

::: exercise exr:cic-compute {level=2 compute=true}
`cic -env` を実行すると、章の環境とそれが拒否する宣言が出力されます。同じ宣言に対する各リカーサーと Lean 4.36.0 の `#print T.rec` の出力を比較し、それぞれの違いを説明します。
:::

::: exercise exr:cic-lean {level=2 lean=true}
Lean で、`#print Nat.rec` と `#check @Nat.add` を実行し、動機、小前提、および 2 つのルールを読みます。 `Nat.add n 0 = n` を `rfl` で証明します。次に、`Nat.add 0 n = n` を `Nat.rec` で証明し、なぜ `rfl` がそこで機能しないのかを述べます。
:::

::: lean exr:cic-lean
:::

::: exercise exr:cic-vec-iota {level=3}
大前提 `Vec.cons α a n v` で、`cic -env` が出力するリカーサ `Vec.rec.{1}` について、@thm:cic-subject-reduction の証明の ι の場合を手動で確認します。各部分の型、ιステップの左辺、右辺の型とその型、両者が等しくなる変換を書きます。
:::

::: exercise exr:cic-defeq-ends {level=3}
$\mathcal{E}$ は公理と定義のみを保持し、η は省略します。 @alg:cic-defeq が、強く正規化している 2 つの項 $a$ と $b$ で終わることを証明します。 $s \to s'$ または $s'$ が $s$ の適切な部分であり、強力な正規化項からの無限降下チェーンがない場合は、リレーション $s \succ s'$ を使用します。
:::

::: exercise exr:cic-nested-twice {level=3}
`T` に 1 つのコンストラクター `node : List (List T) → T` を持たせます。 `List T` を `L1` に、`List (List T)` を `L2` に置き換える、`T'`、`L1`、`L2` の相互宣言を記述します。マップ $\varphi_1 : L1 \to \mathrm{List}\,T'$ および $\varphi_2 : L2 \to \mathrm{List}\,(\mathrm{List}\,T')$ とその逆マップを定義し、それらに対する @thm:cic-nested-reduction の 4 つの方程式のうちの 1 つを証明します。
:::

::: exercise exr:cic-kernel-complete {level=3}
$\mathcal{E}$ が `Nat` をそのコンストラクターとともに定義せずに保持するようにします。フラグメントを、変数 `Nat.zero`、`Nat.succ`、λ 項 $\lambda x{:}A.t$、およびアプリケーションから構築された項とし、各タイプ $A$ は `Nat` および $\to$ から構築されます。 @alg:cic-kernel が、フラグメント内の $t$ と、$A$ および `Nat` と $\to$ から構築された $\Gamma$ の型を使用して、成立する各判定 $\mathcal{E}; \Gamma \vdash t : A$ を受け入れることを証明します。 $\mathrm{Nat.rec}.\{1\}$ が追加されると、なぜ証明がさらに必要になるのですか?
:::

::: exercise exr:cic-coquand1990 {level=4 source=coquand1990}
Coquand と Paulin は、帰納型を構文計算に追加しました。数値を取得する 2 つの方法を比較してください。 $N = \Pi X{:}*.\,X \to (X \to X) \to X$ をゼロ、サクセサー、および反復を含む構文計算に含めます。 (1) $N$ で先行をペアで定義し、数字 $n$ でかかるステップをカウントします。 `Nat.rec`で定義して歩数をカウントします。 (2) `Nat` 誘導性と $\mathrm{Nat.rec}.\{1\}$ で、$\mathrm{Eq}\,\mathrm{Nat}\,0\,1 \to \mathrm{False}$ を証明します。 (3) 構築の微分積分は、各タイプのソート $*$ が最大 1 つの要素を持つモデルによって、ライプニッツの等式を伴う $\neg(\mathrm{Eq}\,N\,0\,1)$ を証明しないことを示します。
:::

::: exercise exr:cic-werner1994 {level=4 source=werner1994}
@thm:cic-sn では、コンストラクターが $\square$ の型の引数をとらない帰納型に対してのみ、$\square$ への再帰関数を許可します。 `U : Prop` に 1 つのコンストラクター `mk : Prop → U` を持たせます。 (1) `U` に `Type` へのリカーサーがあるとします。 $\mathrm{El} : U \to \mathrm{Prop}$ を $\mathrm{El}\,(\mathrm{mk}\,A) \equiv A$ で定義します。 (2) Leanのように、命題の 2 つの証明が定義上等しい理論では、変換ルールを使用して `False` 型の項を導出します。 (3) @thm:cic-sn のどの条件が `U` を除外し、Leanが `U.rec` に与える動機は何ですか?
:::
