---
title: 「規約」
---

λ計算では、規則 $x \mapsto x^2 + 1$ を $\lambda x.\, x^2 + 1$ と書き、そのような規則を理論の対象とします。

::: definition def:lcalc-term (λ項)
無限の変数セット $x, y, z, x', \dots$ を修正します。 **λ 項** は 3 つのルールによって与えられます。

1. 各変数 $x$ は λ 項です。
2. $M$ と $N$ が λ 項の場合、アプリケーション $(M N)$ は λ 項になります。
3. $x$ が変数、$M$ が λ 項の場合、抽象化 $(\lambda x.\, M)$ は λ 項になります。

他に λ 項はありません。この章での「項」は λ 項を意味します。
:::

::: lean def:lcalc-term
:::

アプリケーション$M N$は$N$に適用される$M$で、$\lambda x.\, M$は$x$を$M$に送信する関数です。アプリケーションは左側にグループ化されるため、$M N P$ は $((M N) P)$ となり、$\lambda$ の本体は可能な限り右に移動し、$\lambda x y.\, M$ は $\lambda x.\, \lambda y.\, M$ になります。

@fig:lcalc-tree が描くように、項はツリーであり、このツリー上で再帰によって項の関数を定義します。

## 自由変数と束縛変数

$x$ の出現は、ツリー内でその上にある最も近い $\lambda x$ によってバインドされ、存在しない場合は解放されます。これは F1 の [[境界変数|境界変数]] であり、バインダーとして $\forall$ の代わりに $\lambda$ が使用されています。変数 $x$ は、$x$ が $M$ に自由出現がある場合、**λ項** $M$ の自由変数です。これらの変数の集合 $\operatorname{FV}(M)$ は次の条件を満たします。
$$ \operatorname{FV}(x) = \{ x \}, \qquad \operatorname{FV}(M N) = \operatorname{FV}(M) \cup \operatorname{FV}(N), \qquad \operatorname{FV}(\lambda x.\, M) = \operatorname{FV}(M) \setminus \{ x \}. $$ {#eq:lcalc-fv}
自由変数のない項は閉じられます。 $x (\lambda x.\, x y)$ では、最初の $x$ はフリーで、2 番目はバインドされています。

バインドされた変数の名前のみが異なる 2 つの項は、**α-equivalence** ($M =_\alpha N$) まで等しいと言われます。正確には、$=_\alpha$ は、$M$ にはない $y$ に対して、$\lambda x.\, M =_\alpha \lambda y.\, M[y/x]$ を含む最小の同値関係であり、用語構築ルールによって保存されます。ここからはα相当項を等しいものとして扱います。

::: figure fig:lcalc-tree {fig=f5-lcalc-tree width=1.0}
左が $c_2 = \lambda f x.\, f (f x)$ のツリー、右が $(\lambda x.\, x x)(\lambda y.\, y)$ のツリー。ノード $@$ はアプリケーションであり、左側に関数、右側に引数があります。破線の円弧は、バインドされた各オカレンスをその $\lambda$ に結合し、葉の下の数字はその de Bruijn インデックスです。
:::

@fig:lcalc-tree の数字は名前を完全に削除します。各バインドされたオカレンスを、その *de Bruijn インデックス* (バインダーに到達する途中で渡される $\lambda$ ノードの数) に置き換えます。次に、$\lambda x y.\, x$ と $\lambda y z.\, y$ は両方とも $\lambda\, \lambda\, 1$ になります。2 つの項は、同じインデックスのツリーを持つ場合に正確に α に等価です。

::: algorithm alg:lcalc-parse (用語を読む)
入力: `\x y. x (y z)` などの文字列 ($\lambda$ の場合は `\`)、および名前付き用語のテーブル。出力: 項のツリーと、バインドされた変数の de Bruijn インデックス。

1. 項を原子のリストとして読み取り、左から適用します。アトムは、名前、括弧で囲まれた用語、または `\x1 ... xk.` の後に括弧の終わりまで続く用語です。
2. 名前のリストを現在の位置を中心に、最も内側から順に保持します。
3. 名前をそのリスト内の位置で、それ以外の場合はテーブルの用語で、それ以外の場合は自由変数で置き換えます。
:::

`Parse` は次の手順に従い、`String` は名前を付けてツリーを出力します。

## 代用

$\lambda x.\, M$ を $N$ に適用すると、$x$ の代わりに $N$ を備えた $M$ が得られます。これは F2 (@def:fol-term-substitution) の [[term-substitution|substitution]] ですが、同じ危険性があります。定数関数 $\lambda y.\, x$ に $x$ の $y$ を入れます。素朴な答え $\lambda y.\, y$ が恒等式です。 F2 の @fig:fol-capture と同様に、空き $y$ がキャプチャされました。解決策は、最初にバインドされた変数の名前を変更することです。

$M$ 内の $x$ の自由出現に対する $N$ の置換 $M[N/x]$ は、$M$ の再帰によって定義されます。
$$ x[N/x] = N, \quad y[N/x] = y, \quad (P Q)[N/x] = P[N/x]\, Q[N/x], \quad (\lambda y.\, P)[N/x] = \lambda y.\, P[N/x], $$ {#eq:lcalc-subst}
ここで、$y \ne x$、最後のケースでは、名前変更により $\operatorname{FV}(N) \cup \{ x \}$ の外側で $y$ が選択されます。つまり、$(\lambda y.\, x)[y/x] = \lambda y'.\, y$。 de Bruijn インデックスを使用すると、名前を変更する必要はありません。

::: proposition prop:lcalc-substitution (Substitution lemma) {lean="none: the proof is long and is left to a later pass"}
$x \ne y$ と $x \notin \operatorname{FV}(P)$ とします。それから
$$ M[N/x][P/y] = M[P/y]\, [\, N[P/y]/x \,]. $$
:::

::: proof
$M$ の誘導により。 $M = x$ の場合、両側は $N[P/y]$ になります。 $M = y$ の場合、$x \notin \operatorname{FV}(P)$ なので両側は $P$ になります。他の変数は残ります。アプリケーションは帰納法仮説に従い、$z$ の名前を $x$、$y$、$N$、$P$ から変更した後の $M = \lambda z.\, Q$ も同様です。
:::

::: check chk:lcalc-terms
1. $\lambda x.\, x y \lambda z.\, z x$ 内のすべての括弧に入れて、その自由変数を与えます。
2. $\lambda x y.\, x y$、$\lambda y x.\, y x$、$\lambda x y.\, y x$のどれがα相当ですか?
3. $(\lambda x.\, y x)[x z/y]$ を計算します。
:::
