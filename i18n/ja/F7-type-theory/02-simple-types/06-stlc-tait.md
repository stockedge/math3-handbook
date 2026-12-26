---
title: テイトのメソッド
---

このセクションでは、どの redex が各ステップで短縮されたとしても、型付き用語のすべての縮小が停止することを証明します。 @sec:stlc-weak の証明は、1 つの戦略に従っているため、これを示しません。この方法は Tait の方法です。各型に対して項のセット (その型の還元可能な項) を定義し、それらが強力に正規化されていることと、型付きのすべての項が還元可能であることを証明します。このセクションは、プランと物件の表から始まります。

このセクションの用語は純粋な λ 用語であり、入力はカリーのスタイルで行われます。教会スタイルの用語の消去の削減は、ステップごとにその消去の削減につながるため、結果は教会スタイルの用語にも当てはまります。 SN は強く正規化された純粋項のセットで、$M \in \mathrm{SN}$ の $\nu(M)$ は $M$ (@def:ulc-normalizing) の最長短縮の長さです。

## 用語の帰納法が失敗する理由

用語の帰納法によって、入力されたすべての用語が SN にあるという証明は、アプリケーションで中断されます。 $M$ と $N$ が SN にある場合、$M N$ は次のとおりである必要はありません。$\lambda x.x x$ は正規形であり、$(\lambda x.x x)(\lambda x.x x) = \Omega$ には正規形がありません。タイピングは帰納法に入らなければならず、関数型の項について SN よりも強い何かを言わなければなりません。この項は、適切なタイプの強力に正規化する引数に適用されると、強力に正規化する項を与えると言わなければなりません。 Tait のアイデアは、型の帰納法によってこれを定義にすることです。

::: definition def:stlc-reducible (可約項)
タイプ $A$ ごとに、$A$ の帰納法によって純粋な項のセット $\mathrm{Red}_A$ を定義します。

1. 原子の場合は $\mathrm{Red}_A = \mathrm{SN}$ $A$。
2. $\mathrm{Red}_{A \to B}$ は、$N \in \mathrm{Red}_A$ ごとに $M N \in \mathrm{Red}_B$ となるような $M$ の項のセットです。

$\mathrm{Red}_A$ の項は、$A$ 型の **簡約可能な項** です。用語が抽象化されていない場合、つまり変数またはアプリケーションである場合、その用語は中立です。
:::

::: lean def:stlc-reducible
:::

セット $\mathrm{Red}_A$ は、入力されたかどうかに関係なく、純粋な用語を保持します。中立用語 $M$ には、引数の前に置くとリデックスが作成されないという特性があります。$M$ は $\lambda$ ではないため、$M N$ のリデックスは、$M$ と $N$ のリデックスになります。

## 計画

証明には 4 つのステップがあります。

1. $A$ (@prop:stlc-reducible-sn) の帰納法により、各集合 $\mathrm{Red}_A$ の 3 つの性質を証明します。 1 つ目は、還元可能な項が強く正規化していることを示しています。残りの 2 つは、誘導が通過する必要があるものです。
2. 変数 (@lem:stlc-abstraction) に還元可能な項を入れた後でその本体が還元可能な場合、抽象概念が還元可能であることを証明します。
3. 型付け導出の帰納法により、自由変数に還元可能な項を入れた型付き項が還元可能であること (@thm:stlc-tait) を証明します。ステップ 2 は ${\to}\mathrm{I}$ の場合です。
4. 変数そのものを自由変数 (@thm:stlc-strong-normalization) に置きます。変数はステップ 1 によって還元可能であるため、すべての型付き項は還元可能であり、強力に正規化されます。

表に述語をリストします。各行は、型の帰納法によって定義または証明されます。

|述語 |原子の場合$A \to B$の場合 |
| --- | --- | --- |
| $M \in \mathrm{Red}_A$ | $M \in \mathrm{SN}$ |すべての $N \in \mathrm{Red}_A$ 用の $M N \in \mathrm{Red}_B$ |
| CR1: $\mathrm{Red}_A \subseteq \mathrm{SN}$ |定義 | $B$ の場合は CR1、$A$ の場合は CR3 から |
| CR2: $\to_\beta$ でクローズ | SN の項の縮小は SN にあります | $B$のCR2から |
| CR3: $\mathrm{Red}_A$ のすべての 1 ステップ リダクションを含む中立項は $\mathrm{Red}_A$ にあります。無限リダクションは 1 ステップ リダクションを通過します。 $A$ の場合は CR1 と CR2、$B$ の場合は CR3 から |

@fig:stlc-reducibility がセットを描画します。

::: figure fig:stlc-reducibility {fig=f7-stlc-reducibility width=1.0}
3 種類の還元項。各タイプ $A$ について、外側のボックスはすべての純粋な項のセット、中央のボックスは SN、内側のボックスは $\mathrm{Red}_A$ です。 $\Omega$ という用語は SN の範囲外です。アトム $o$ の場合、内側のボックスはすべて SN です。 $o \to o$ の場合、これは小さくなります。$\lambda x.x x$ は SN にありますが、$\mathrm{Red}_{o \to o}$ にはありません。SN にある $\lambda x.x x$ に適用されるため、$\Omega$ になります。 $(o \to o) \to o$ の場合、$\omega = \lambda x.x x$ では、$\lambda f.f\,\omega\,\omega$ という用語は SN にはありますが、$\mathrm{Red}_{(o \to o) \to o}$ にはありません。これは、$\mathrm{Red}_{o \to o}$ にある $\lambda a.a$ に適用されるため、$\Omega$ になります。ただし、$N \in \mathrm{Red}_{o \to o}$ ごとに $N N \in \mathrm{SN}$ があるため、$\lambda x.x x$ は $\mathrm{Red}_{(o \to o) \to o}$ 内にあります。変数 $y : o$、$\lambda x.x$、および $\lambda f.f y$ は、3 つのタイプの型付き項であり、内側のボックスにあります。
:::

## ステップ 1: 3 つのプロパティ

::: proposition prop:stlc-reducible-sn (還元可能な項の性質)
すべてのタイプ $A$:

1. (CR1) $\mathrm{Red}_A \subseteq \mathrm{SN}$。
2. (CR2) $M \in \mathrm{Red}_A$ と $M \to_\beta M'$ の場合は、$M' \in \mathrm{Red}_A$。
3. (CR3) $M$ がニュートラルで、$M \to_\beta M'$ を持つすべての $M'$ が $\mathrm{Red}_A$ にある場合は、$M \in \mathrm{Red}_A$。

特に、CR3 では、変数は中立であり、1 段階のリダクションがないため、すべての変数は $\mathrm{Red}_A$ になります。
:::

::: proof
$A$ の帰納法により、3 つの性質を一緒に証明します。

$A$ を原子とするので、$\mathrm{Red}_A = \mathrm{SN}$ となります。 CR1 は定義上成立します。 CR2 の場合、$M'$ を無限に縮小すると、前にステップ $M \to_\beta M'$ を付けた $M$ の 1 つが得られます。 CR3 の場合、$M$ の無限削減はステップ $M \to_\beta M'$ から始まり、$M'$ の無限削減として続きます。したがって、そのようなすべての $M'$ が SN にある場合、$M$ も同様です。

タイプを $A \to B$ とし、$A$ と $B$ として知られる 3 つのプロパティを持ちます。

CR1 の場合、$M \in \mathrm{Red}_{A \to B}$ および $x$ を変数とします。次に、$A$ の CR3 による $x \in \mathrm{Red}_A$、したがって $M x \in \mathrm{Red}_B$、そして $B$ の CR1 による $M x \in \mathrm{SN}$。無限縮小 $M \to_\beta M_1 \to_\beta M_2 \to_\beta \cdots$ は無限縮小 $M x \to_\beta M_1 x \to_\beta M_2 x \to_\beta \cdots$ を与えるため、何もなく、$M \in \mathrm{SN}$ になります。

CR2 の場合は、$M \in \mathrm{Red}_{A \to B}$、$M \to_\beta M'$、$N \in \mathrm{Red}_A$ とします。次に、$M N \in \mathrm{Red}_B$ と $M N \to_\beta M' N$、つまり $B$ の CR2 による $M' N \in \mathrm{Red}_B$ です。つまり$M' \in \mathrm{Red}_{A \to B}$。

このアイデアを実行する CR3 では、$M$ を $\mathrm{Red}_{A \to B}$ のすべての 1 ステップ リダクションでニュートラルにし、$N \in \mathrm{Red}_A$ にします。 $M N \in \mathrm{Red}_B$ を表示する必要があります。 $A$、$N \in \mathrm{SN}$ については CR1 により、$\nu(N)$ については帰納法により主張を証明します。 $M N$ という用語は中立であるため、$B$ の CR3 によって、$M N$ の各 1 ステップの削減が $\mathrm{Red}_B$ にあることを示すのに十分です。 $M$ は抽象化ではないため、$M N$ は redex ではなく、$M N$ のステップは $M$ 内のステップまたは $N$ 内のステップです。ステップ $M N \to_\beta M' N$ は仮説により $M' \in \mathrm{Red}_{A \to B}$ を与えるので、$M' N \in \mathrm{Red}_B$ になります。ステップ $M N \to_\beta M N'$ は、$A$、$\nu(N') < \nu(N)$ に対して CR2 により $N' \in \mathrm{Red}_A$ を与えるので、帰納法仮説により $M N' \in \mathrm{Red}_B$ になります。
:::

::: lean prop:stlc-reducible-sn
:::

CR3 では中立的な条件が必要になります。 $M$ が $\lambda x.P$ の抽象化である場合、$M N$ はルートにステップ $(\lambda x.P) N \to_\beta P[x := N]$ を持ちますが、これは $M$ または $N$ 内のステップではありません。 $M$ の削減に関する仮説は、このステップについては何も述べていません。ステップ 2 はこのケースを扱います。

## ステップ 2: 抽象化

このステップでは、置換と削減に関する事実を使用します。

::: lemma lem:stlc-subst-step (置換によりステップが維持されます)
$P \to_\beta P'$ の場合、すべての項 $N$ および変数 $x$ に対して $P[x := N] \to_\beta P'[x := N]$。
:::

::: proof
By induction on the definition of $\to_\beta$.ルートのステップの $P = (\lambda y.Q) R$ と $P' = Q[y := R]$ は、$y$ の名前が $y \ne x$ と $y \notin \operatorname{FV}(N)$ に変更されます。次に、$P[x := N] = (\lambda y.Q[x := N])(R[x := N])$、これは $Q[x := N][y := R[x := N]]$ に進み、これは置換補題 (@thm:ulc-substitution-lemma) による $Q[y := R][x := N] = P'[x := N]$ です。 $P$ の一部の内部のステップは、帰納法仮説により、$P[x := N]$ の同じ部分の内部のステップになります。
:::

::: lean lem:stlc-subst-step
:::

::: lemma lem:stlc-abstraction (還元可能な抽象化)
If $P[x := N] \in \mathrm{Red}_B$ for every $N \in \mathrm{Red}_A$, then $\lambda x.P \in \mathrm{Red}_{A \to B}$.
:::

::: proof
$N \in \mathrm{Red}_A$ にしましょう。 $(\lambda x.P) N \in \mathrm{Red}_B$ を表示する必要があります。変数 $x$ は $\mathrm{Red}_A$ にあるため、CR1 による $P = P[x := x] \in \mathrm{Red}_B$ および $P \in \mathrm{SN}$。 $N \in \mathrm{SN}$も。補題の性質を持つすべての $P$ とすべての $N \in \mathrm{Red}_A$ について、$\nu(P) + \nu(N)$ に対する帰納法によって主張を証明します。

$(\lambda x.P) N$ という用語は中立であるため、$B$ の CR3 によって、その各 1 ステップ削減が $\mathrm{Red}_B$ にあることを示すだけで十分です。 3種類あります。

1. ルートのステップでは $P[x := N]$ が得られますが、これは $P$ のプロパティにより $\mathrm{Red}_B$ になります。
2. $P$ 内でステップを実行すると、$(\lambda x.P') N$ と $P \to_\beta P'$ が得られます。すべての $N'' \in \mathrm{Red}_A$、@lem:stlc-subst-step による $P[x := N''] \to_\beta P'[x := N'']$、つまり CR2 による $P'[x := N''] \in \mathrm{Red}_B$。したがって、$P'$ には補題のプロパティがあり、$\nu(P') < \nu(P)$ になります。 the induction hypothesis gives $(\lambda x.P') N \in \mathrm{Red}_B$.
3. $N$ 内でステップを実行すると、$(\lambda x.P) N'$ と $N \to_\beta N'$ が得られます。次に、CR2 と $\nu(N') < \nu(N)$ によって $N' \in \mathrm{Red}_A$ となるため、帰納法仮説により $(\lambda x.P) N' \in \mathrm{Red}_B$ が得られます。
:::

::: lean lem:stlc-abstraction
:::

## Step 3: every typed term is reducible

ステップ 3 の帰納法により、すべての自由変数の項が一度に設定されます。異なる変数 $x_1, \dots, x_n$ と用語 $N_1, \dots, N_n$ の場合、すべての変数を一度に使用する @def:ulc-substitution の句によって同時置換 $M[x_1 := N_1, \dots, x_n := N_n]$ が定義されます。変数 $x_i$ が $N_i$ になり、別の変数が残り、部分ごとにアプリケーションが実行されます。抽象化の場合、$y$ の後の $(\lambda y.P)[x_1 := N_1, \dots, x_n := N_n] = \lambda y.P[x_1 := N_1, \dots, x_n := N_n]$ は、各 $x_i$ および各 $N_i$ の自由変数とは異なるように名前が変更されます。リストには $\vec{x} := \vec{N}$ と書き込みます。このように$y$の名前を変更すると、
$$ P[\vec{x} := \vec{N}][y := N] = P[\vec{x} := \vec{N}, y := N] $$ {#eq:stlc-同時}
$P$ の帰納法により、$N$ の各項に対して。双方とも、$x_i$ に $N_i$ を、$y$ に $N$ を配置します。また、$y$ はどの $N_i$ にも空きがないため、2 番目の置換では $N_i$ のコピー内では何も変更されません。

::: theorem thm:stlc-tait (入力された用語は削減可能です)
$x_1 : A_1, \dots, x_n : A_n \vdash M : B$ とし、$i = 1, \dots, n$ を $N_i \in \mathrm{Red}_{A_i}$ とします。続いて$M[x_1 := N_1, \dots, x_n := N_n] \in \mathrm{Red}_B$。
:::

::: proof
$\Gamma \vdash M : B$ の導出に関する帰納法により、$\Gamma = x_1 : A_1, \dots, x_n : A_n$ を使用して、すべてのリスト $\vec{N}$ を一度に実行します。

最後のルールが var の場合、一部の $i$ および $M[\vec{x} := \vec{N}] = N_i \in \mathrm{Red}_{A_i}$ については、$M = x_i$ および $B = A_i$ になります。

最後のルールが ${\to}\mathrm{E}$ の場合、$M = P Q$ と $\Gamma \vdash P : C \to B$ および $\Gamma \vdash Q : C$。帰納法仮説によれば、$P[\vec{x} := \vec{N}] \in \mathrm{Red}_{C \to B}$ と $Q[\vec{x} := \vec{N}] \in \mathrm{Red}_C$ なので、$\mathrm{Red}_{C \to B}$ の定義によれば、それらのアプリケーション ($M[\vec{x} := \vec{N}]$) は $\mathrm{Red}_B$ にあります。

最後のルールがこのアイデアを伝える ${\to}\mathrm{I}$ である場合、$M = \lambda y.P$ および $B = C \to D$ と $\Gamma, y : C \vdash P : D$ になります。 @prop:stlc-weakening の証明のように、項および導出で $y$ の名前を変更します。これにより、$y$ は各 $x_i$ とは異なり、どの $N_i$ でも自由ではなくなります。続いて$M[\vec{x} := \vec{N}] = \lambda y.P[\vec{x} := \vec{N}]$。 $N \in \mathrm{Red}_C$にしましょう。 @eq:stlc-simultaneous、$P[\vec{x} := \vec{N}][y := N] = P[\vec{x} := \vec{N}, y := N]$、およびリスト $\vec{N}, N$ を含む $\Gamma, y : C \vdash P : D$ の導出のための帰納仮説により、この項は $\mathrm{Red}_D$ にあることがわかります。したがって、@lem:stlc-abstraction は $\lambda y.P[\vec{x} := \vec{N}] \in \mathrm{Red}_{C \to D}$ になります。
:::

::: lean thm:stlc-tait
:::

帰納法は導出に基づいており、このステートメントはすべての置換に対して一度に当てはまります。これが置換の理由です。「$\Gamma \vdash M : B$ の場合、$M \in \mathrm{Red}_B$」という単純なステートメントでは、${\to}\mathrm{I}$ の場合には $P[y := N] \in \mathrm{Red}_D$ が必要ですが、これは $P$ 自体に関するものではなく、帰納仮説は適用されません。

## ステップ 4: 強力な正規化

::: theorem thm:stlc-strong-normalization (強力な正規化)
Church または Curry のスタイルで、単純に型付けされた λ 計算のすべての型付け可能な項は、強力に正規化されています。
:::

::: proof
$x_1 : A_1, \dots, x_n : A_n \vdash M : B$ にしましょう。各変数 $x_i$ は、@prop:stlc-reducible-sn による $\mathrm{Red}_{A_i}$ にあります。したがって、@thm:stlc-tait と $N_i = x_i$ は、CR1 によって $M = M[x_1 := x_1, \dots, x_n := x_n] \in \mathrm{Red}_B$ と $M \in \mathrm{SN}$ を与えます。教会スタイルの用語には強力な正規化消去があり、その各縮小は同じ長さの縮小まで消去されるため、強力な正規化も行われます。
:::

::: lean thm:stlc-strong-normalization
:::

弱い正規化 (@thm:stlc-weak-normalization) が再び続き、さらに続きます。すべての戦略は正規形に達し、第 1 章のチャーチ・ロッサーの定理によれば、それは同じ正規形になります。したがって、2 つの型付き項は、同じ正規形を持つ場合に正確に β 変換可能であり、これは両方を正規化することで決定できます。Leanは、より多くのルールを使用して、同様の方法でその定義的等価性をチェックしますが、そのチェックは一般に決定手順ではなく、第 12 章でこれに戻ります。

`ExampleLongest_typed` は、最大 $10$ のサイズの $6376$ の型付け可能な閉項に関する定理をチェックします。それぞれについて、第 1 章の `Longest` はリダクション グラフ全体を検索し、それが有限であることを発見します。最大の $\nu$ は $3$、つまりタイプ $\alpha \to \alpha$ の用語 $\lambda x.(\lambda y.y(y x))(\lambda y.y)$ です。テストではこれらの項に関する定理が確認され、証明では他のすべての項がカバーされます。

この方法は後の正規化証明の方法である。 Tait は 1967 年にこれをゲーデルのシステム T に導入しました。これは、単純に型付けされた微積分 [@tait1967] にリカーサーを使用して自然数を加算します。 @sec:stlc-expressive はリカーサーが必要な理由を示し、@exr:stlc-tait1967 は Tait の証明に従います。ジラールはこれをシステム F に拡張しました。システム F では、型は数量化された型 $\forall \alpha.A$ になる可能性があり、型の帰納は現状では機能しません。彼の約分候補は、セット $\mathrm{Red}_A$ を CR1 から CR3 [@girard1989] を満たすすべてのセットで置き換えます。第 6 章ではその証明が示されています。 3つの物件CR1、CR2、CR3の名前はジラールの記述から取られている。

::: check chk:stlc-tait
1. 定義から、@thm:stlc-tait を除いて、$\lambda x.x$ が $\mathrm{Red}_{o \to o}$ にあることを示します。
2. $\lambda x.x x$は$\mathrm{Red}_o$にありますか？ $\mathrm{Red}_{o \to o}$にありますか？
3. $A \to B$ の CR3 の証明で、$A$ のどの性質が $\nu(N)$ での帰納を可能にし、$A$ のどの性質が $N' \in \mathrm{Red}_A$ を与えますか?
:::
