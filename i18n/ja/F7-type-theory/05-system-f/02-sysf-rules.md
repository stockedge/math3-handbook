---
title: 「ルール」
---

システム F には、これまでと同様に項変数 $x, y, z, \dots$ と型変数 $X, Y, Z, \dots$ の 2 種類の変数があります。

## 種類と用語

::: definition def:sysf-types (システムFの種類)
システム F の型は文法によって構築されます
$$ A, B ::= X \mid A \to B \mid \forall X.A. $$
$\forall X.A$ では、型変数 $X$ がスコープ $A$ でバインドされます。自由型変数 $\operatorname{FTV}(A)$ は λ 項の自由変数として定義され、@def:ulc-alpha のように束縛変数の名前のみが異なる型が識別されます。置換 $A[X := B]$ は、$A$ の自由 $X$ を $B$ に置き換え、$A$ のバインド変数の名前を変更して、@def:ulc-substitution のように、$B$ の自由変数がキャプチャされないようにします。 $\forall$ を持つ型は **多態性型** です。
:::

::: lean def:sysf-types
:::

したがって、$\forall X.X \to X$ と $\forall Y.Y \to Y$ は同じタイプであり、$(\forall Y.X \to Y)[X := Y] = \forall Z.Y \to Z$ です。矢印は右にグループ化し、$\forall X$ は可能な限り右に到達します。$\forall X.X \to X$ は $\forall X.(X \to X)$ です。

::: definition def:sysf-typing (システムF)
Church スタイルの System F の用語は次のとおりです。
$$ M, N ::= x \mid \lambda x{:}A.M \mid M N \mid \Lambda X.M \mid M\,[A]. $$
$\Lambda X.M$ という用語は $M$ の $X$ をバインドし、$M\,[A]$ は $M$ をタイプ $A$ に適用します。コンテキスト $\Gamma$ は型を持つ個別の用語変数のリストであり、$\operatorname{FTV}(\Gamma)$ は型が自由な型変数のセットです。 **システム F** は、ルール var、${\to}\mathrm{I}$、${\to}\mathrm{E}$、@def:stlc-typing、およびさらに 2 つを使用して、判定 $\Gamma \vdash M : A$ を導き出します。
$$ \dfrac{\Gamma \vdash M : A}{\Gamma \vdash \Lambda X.M : \forall X.A}\ {\forall}\mathrm{I}\ (X \notin \operatorname{FTV}(\Gamma)) \qquad \dfrac{\Gamma \vdash M : \forall X.A}{\Gamma \vdash M\,[B] : A[X := B]}\ {\forall}\mathrm{E} $$
リダクション $\to_\beta$ は、2 つのルールを含む項フォーマーの下で閉じられる最小の関係です。
$$ (\lambda x{:}A.M)\,N \to_\beta M[x := N], \qquad (\Lambda X.M)\,[B] \to_\beta M[X := B], $$
ここで、$M[X := B]$ は、$M$ 内の型の $X$ を $B$ に置き換えます。 2 つを区別する必要がある場合、2 番目は $\beta\forall$ ステップです。第 1 章と同様に、0 個以上のステップについては $\twoheadrightarrow_\beta$ と書き、生成される等価性については $=_\beta$ と書きます。
:::

::: lean def:sysf-typing
:::

用語の各形式には 1 つのルールがあるため、用語は派生の最後のルールを修正します。 $M$ の帰納法により、@prop:stlc-unique-type のように、用語はコンテキスト内で、バインドされた型変数の名前まで、最大で 1 つの型を持ちます。 ${\forall}\mathrm{I}$ のサイド条件は、タイプ $X$ が任意であることを示しています。$\Gamma$ の仮定はそれについて何も示しません。これがないと、$x : X \vdash x : X$ は $x : X \vdash \Lambda X.x : \forall X.X$ を与え、次に @sec:sysf-encodings の型 $\mathrm{Bool}$ に対して $x : X \vdash (\Lambda X.x)\,[\mathrm{Bool}] : \mathrm{Bool}$ を与え、項 $\Lambda X.\lambda x{:}X.(\Lambda X.x)\,[\mathrm{Bool}]$ は引数を返しますが、型 $\forall X.X \to \mathrm{Bool}$ を持ちます。このルールは、名前を $\Lambda X_1.x$ に変更した後、コンテキスト $x : X$ 内の $\Lambda X.x$ に適用され、無害なタイプ $\forall X_1.X$ が与えられます。

## チェッカー

`examples/F7/sysf` のチェッカーは、さらに 2 つのケースを含む第 2 章のチェッカーです。 `id` や数値などのライブラリの用語は、その定義のタイプを持つリーフ `def` です。新しいケースは次のとおりです。

```go file=examples/F7/sysf/check.go region=sysf-check
case TLam:
    if g.freeIn(m.Name) { // rename the bound variable, so that it is not free in g
        y := fresh(m.Name, func(z string) bool { return g.freeIn(z) || ftv(z, m.M) })
        m = TL(y, SubstT(m.M, m.Name, TV(y)))
        d.Term = m
    }
    p, err := Check(g, m.M)
    if err != nil {
        return nil, err
    }
    d.Rule, d.Type, d.Premises = "∀I", All(m.Name, p.Type), []*Deriv{p}
case TApp:
    p, err := Check(g, m.M)
    if err != nil {
        return nil, err
    }
    if p.Type.Kind != Forall {
        return nil, fmt.Errorf("(∀E) %s has type %s, not a type ∀X.A", m.M, p.Type)
    }
    d.Rule, d.Type, d.Premises = "∀E", TSubst(p.Type.R, p.Type.Name, m.Ann), []*Deriv{p}
```

::: algorithm alg:sysf-check (システム F での型チェック)
`Check(g, m)` は、`m` の形式に対する 1 つのルールに従い、最初に前提をチェックし、導出または失敗したルールを返します。 $\Lambda X.M$ では、$\Gamma$ で $X$ が空いている場合、$X$ の名前が変更されます。 $M\,[B]$ では、$M$ のタイプ $\forall X.A$ が必要で、キャプチャを回避する `TSubst` を使用して $X$ の代わりに $B$ を使用します。各サブタームを 1 回訪問し、各サブタームで型を比較または置換します。
:::

::: lean alg:sysf-check
:::

コマンド `sysf -check "id [Nat] 2"` は、結論の下に前提をインデントして導出を出力します。

```text
(→E) ⊢ id [Nat] 2 : Nat
  (∀E) ⊢ id [Nat] : Nat → Nat
    (def) ⊢ id : ∀X.X → X
  (def) ⊢ 2 : Nat
```

タイプ $\mathrm{Nat}$ は @sec:sysf-encodings で定義されます。 $\lambda x{:}\forall X.X \to X.x\,[\forall X.X \to X]\,x$ という用語の型は $(\forall X.X \to X) \to \forall X.X \to X$ です。引数の型のインスタンスの後に、その引数をそれ自体に適用します。消去タイプの$\lambda x.x x$には簡易タイプがありません。

## 置換と主題の削減

::: proposition prop:sysf-substitution (代用)
1. $\Gamma, x : A \vdash M : B$ と $\Gamma \vdash N : A$ の場合は、$\Gamma \vdash M[x := N] : B$。
2. $\Gamma \vdash M : A$ の場合は、$\Gamma[X := B] \vdash M[X := B] : A[X := B]$ になります。$\Gamma[X := B]$ は、$\Gamma$ の各タイプに代入されます。
:::

::: proof
1. @prop:stlc-substitution と同様に、$M$ で帰納法を使用し、さらに 2 つのケースを使用します。 $M = \Lambda Y.P$ の場合は、$\Gamma$、$A$、または $N$ で空きがないように、$Y$ の名前を変更します。次に、$B = \forall Y.C$ と $\Gamma, x : A \vdash P : C$。帰納法仮説は $\Gamma \vdash P[x := N] : C$ を与え、$Y \notin \operatorname{FTV}(\Gamma)$ なので ${\forall}\mathrm{I}$ が適用されます。 $M = P\,[C]$ の場合、帰納法仮説を $P$ に適用し、次に ${\forall}\mathrm{E}$ に適用します。
2. 帰納法による導出。 var の場合、$\Gamma$ の $x : A$ は、$\Gamma[X := B]$ の $x : A[X := B]$ になります。 $\to$のルールは補欠での通勤となります。 ${\forall}\mathrm{I}$ の場合、$M = \Lambda Y.P$ と $A = \forall Y.C$ を $\Gamma \vdash P : C$ と $Y \notin \operatorname{FTV}(\Gamma)$ にします。 $Y$ の名前を $Y \ne X$ と $Y \notin \operatorname{FTV}(B)$ にも変更します。帰納法仮説により $\Gamma[X := B] \vdash P[X := B] : C[X := B]$ が得られ、$\Gamma[X := B]$ では $Y$ が空いていないため、${\forall}\mathrm{I}$ により型 $\forall Y.C[X := B] = A[X := B]$ が得られます。 ${\forall}\mathrm{E}$ の場合、$M = P\,[D]$ と $A = C[Y := D]$ を $\Gamma \vdash P : \forall Y.C$ とし、$Y$ の名前を以前と同じように変更します。帰納仮説と ${\forall}\mathrm{E}$ は型 $C[X := B][Y := D[X := B]]$ を与えます。これは、型の置換補題により $C[Y := D][X := B]$ であり、$C$ に対する帰納法によって @thm:ulc-substitution-lemma として証明されます。
:::

::: lean prop:sysf-substitution
:::

::: theorem thm:sysf-subject-reduction (被験者の削減)
$\Gamma \vdash M : A$ と $M \to_\beta N$ の場合は、$\Gamma \vdash N : A$。
:::

::: proof
ステップ上の誘導により、すべての $\Gamma$ と $A$ を一度に実行します。ルートの $\beta$ ステップは、@prop:sysf-substitution のパート 1 を含む @thm:stlc-subject-reduction のケースです。ルートの $\beta\forall$ ステップの場合、$M = (\Lambda X.P)\,[B]$ および $N = P[X := B]$。導出の最後のルールは ${\forall}\mathrm{E}$ であるため、$\Gamma \vdash \Lambda X.P : \forall X.C$ を含む $A = C[X := B]$、その上のルールは ${\forall}\mathrm{I}$ であるため、$P$ と $C$ を合わせた $X$ の名前変更後、$\Gamma \vdash P : C$ と $X \notin \operatorname{FTV}(\Gamma)$ になります。パート 2 では、$\Gamma[X := B] \vdash P[X := B] : C[X := B]$ と、$\Gamma$ では $X$ が空いていないため、$\Gamma[X := B] = \Gamma$ が与えられます。 @thm:stlc-subject-reduction のように、項の内部のステップは帰納仮説と項の形式の規則に基づいて行われます。 $\Lambda X.P$ および $P\,[B]$ の場合、ルールは ${\forall}\mathrm{I}$ および ${\forall}\mathrm{E}$ であり、$\Gamma$ が変化しないため、${\forall}\mathrm{I}$ の副条件は true のままになります。
:::

::: lean thm:sysf-subject-reduction
:::

パッケージのテスト `TestArithmetic` は、実行する各リダクションに沿って定理をチェックします。リダクションの各項は最初の項の型を取得します。

::: theorem thm:sysf-church-rosser (Church and Rosser for System F) {lean="none: the proof needs parallel reduction for the terms and types of System F with the lemmas on two kinds of substitution, which is long"}
$M \twoheadrightarrow_\beta N_1$ と $M \twoheadrightarrow_\beta N_2$ の場合、一部の $P$ については $N_1 \twoheadrightarrow_\beta P$ と $N_2 \twoheadrightarrow_\beta P$。
:::

::: proof
@thm:ulc-church-rosser の証明が通ります。 @def:ulc-parallel の並列削減にルールを追加します: $M \Rightarrow M'$ の場合は $\Lambda X.M \Rightarrow \Lambda X.M'$ と $M\,[B] \Rightarrow M'\,[B]$、$M \Rightarrow M'$ の場合は $(\Lambda X.M)\,[B] \Rightarrow M'[X := B]$。 $M$ が $\Lambda$ ではない場合、完全な開発に $(\Lambda X.M)^* = \Lambda X.M^*$、$((\Lambda X.M)\,[B])^* = M^*[X := B]$、および $(M\,[B])^* = M^*\,[B]$ という条項を追加します。 @lem:ulc-parallel はもう 1 つ成り立ち、$M \Rightarrow M'$ は $M[X := B] \Rightarrow M'[X := B]$ を与え、$\Rightarrow$ の規則の帰納法によって証明されます。型は削減されないため、型の置換によってリデックスは変更されません。 @thm:ulc-triangle の証明では、新しいケース $M = (\Lambda X.P)\,[B]$ は、@lem:ulc-parallel のパート 3 の代わりにこのパートを備えたケース 4 です。残りの証明は同じです。
:::

## チャーチスタイルとカレースタイル

用語の $|M|$ を消去すると、そのタイプ ($|x| = x$、$|\lambda x{:}A.M| = \lambda x.|M|$、$|M N| = |M|\,|N|$、$|\Lambda X.M| = |M|$、および $|M\,[A]| = |M|$) が削除されます。 $M$ の $\beta$ ステップは、$|M|$ の $\beta$ ステップを与え、$\beta\forall$ ステップは $|M|$ を変更しません。したがって、$M$ のリダクションと、それによって得られる $|M|$ のリダクションは、同じ数の $\beta$ ステップを持ち、型付きリダクションには、さらに $\beta\forall$ ステップがあります。 $\mathrm{add}\,\overline{2}\,\overline{3}$ および $\mathrm{mul}\,\overline{2}\,\overline{3}$ の場合、`sysf -norm` は、$10$ および $30$ $\beta$ ステップ、$3$ および $9$ $\beta\forall$ ステップ、および $10$ および $30$ の消去ステップをカウントします。

Curry のスタイルでは、項は純粋な λ 項であり、$\forall$ のルールによって項は変更されません。
$$ \dfrac{\Gamma \vdash M : A}{\Gamma \vdash M : \forall X.A}\ (X \notin \operatorname{FTV}(\Gamma)) \qquad \dfrac{\Gamma \vdash M : \forall X.A}{\Gamma \vdash M : A[X := B]} $$
導出の帰納法により、$\Gamma \vdash M : A$ は、教会スタイルの用語 $M'$ と $\Gamma \vdash M' : A$ の $M = |M'|$ が正確にカリーのスタイルに保持されます。ここで、$\Gamma$ では用語変数は同じ型を持ちます。カリー スタイルのルールは構文によって指示されません。$M$ には、2 つの新しいルールがどこで使用されたか、またはどの $B$ で使用されたかは示されていません。単純型については、第 2 章で統合による主要な型を見つけました。システム F の場合、そのようなアルゴリズムは存在しません。

::: theorem thm:sysf-wells (Wells) {lean="none: the proof needs a reduction from the semi-unification problem, which is long"}
純粋な λ 項 $M$ の場合、カリー形式システム F に $\Gamma \vdash M : A$ を伴う $\Gamma$ および $A$ が存在するかどうかは決定できません。また、指定された $\Gamma$、$M$、および $A$ について、$\Gamma \vdash M : A$ かどうかも決定できません。
:::

証明のない定理 [@wells1999] を述べます。この証明により、項間の方程式に関する決定不可能な問題である半統一性が型検査に帰着します。 Church のスタイルでは、用語にインスタンスが含まれるため、@alg:sysf-check が両方の質問を決定します。これが、Lean が型引数を要求するか、他の引数から型引数を見つける理由です。

::: check chk:sysf-rules
1. $\vdash \mathrm{id}\,[\forall X.X \to X]\,\mathrm{id} : \forall X.X \to X$ の導出を与えてください。
2. $(\forall Y.X \to Y \to Z)[Z := Y]$とは何ですか?
3. $(\Lambda X.\lambda x{:}X.x)\,[A]\,N$ はどの $\beta$ および $\beta\forall$ ステップを実行しますか?また、用語の消去は何ですか?
:::
