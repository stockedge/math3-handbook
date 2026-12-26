---
title: 「初期機能と構成」
---

レジスタプログラムは命令のリストであり、その意味は実行です。アルゴリズムを記述する別の方法もあります。一目で計算可能な関数をいくつか与え、古い関数から新しい関数を構築するルールをいくつか与えます。各ルールは、古い関数のアルゴリズムを新しい関数のアルゴリズムに変えます。関数は、ルール アプリケーションの有限リストによって生成されるときに、そのクラスに属します。このようなリストもプログラムですが、機械ではなく定義です。レジスタも状態も時間もありません。

この章では、すべての関数は $\mathbb{N}$ の引数と値を備えた合計であり、少なくとも 1 つの引数を持ちます。引数のタプル $(x_1, \dots, x_k)$ には $x$ を書き、$x_1, \dots, x_k$ の最大のものには $\max x$ を書きます。

::: definition def:prec-initial (初期機能と構成)
**初期関数**は次のとおりです。

1. ゼロ関数 $\operatorname{zero} \colon \mathbb{N} \to \mathbb{N}$、$\operatorname{zero}(x) = 0$ ;
2. 後継の$\operatorname{succ} \colon \mathbb{N} \to \mathbb{N}$、$\operatorname{succ}(x) = x + 1$。
3. $1 \le i \le k$、投影 $\operatorname{proj}^k_i \colon \mathbb{N}^k \to \mathbb{N}$、$\operatorname{proj}^k_i(x_1, \dots, x_k) = x_i$ の場合。

$l, k \ge 1$、$g \colon \mathbb{N}^l \to \mathbb{N}$、$f_1, \dots, f_l \colon \mathbb{N}^k \to \mathbb{N}$ とします。 [[合成]] $g \circ (f_1, \dots, f_l)$ は、関数 $h \colon \mathbb{N}^k \to \mathbb{N}$ です。
$$ h(x) = g(f_1(x), \dots, f_l(x)). $$
:::

::: lean def:prec-initial
:::

$l = 1$ の場合、これは F1 の構成 $g \circ f_1$ です。各初期関数は数行のレジスタプログラムで計算され、@prop:rgm-macro がプログラムを構成します。したがって、合成によって初期関数から構築されたすべての関数は計算可能です。

## どのような構成が行われるか

プロジェクションはアイドル状態に見えますが、構成により議論を動かします。 $g \colon \mathbb{N}^2 \to \mathbb{N}$ にしましょう。それから
$$ g \circ (\operatorname{proj}^2_2, \operatorname{proj}^2_1)(x, y) = g(y, x), \quad g \circ (\operatorname{proj}^1_1, \operatorname{proj}^1_1)(x) = g(x, x), \quad g \circ (\operatorname{proj}^3_1, \operatorname{proj}^3_3)(x, y, z) = g(x, z). $$
したがって、引数を交換したり、引数を繰り返したり、関数が無視する引数を追加したりすることがあります。今後は、投影を書かずにこれを実行し、たとえば $h(x, y, z) = g(x, z)$ と書きます。

定数はゼロとその後継から来ます。 $k$ 引数の定数関数 $c$ は次のとおりです。
$$ \underbrace{\operatorname{succ} \circ \cdots \circ \operatorname{succ}}_{c} \circ \operatorname{zero} \circ \operatorname{proj}^k_1 . $$
$c$とも書きます。

構成自体はそれほど遠くありません。合成によって初期関数から構築されたすべての関数は、定数 $c$ または $x_i + c$ の形式になります。証明は構造上の帰納法によって行われます。初期関数はこれらの形式を持ち、そのような関数をそのような関数に入れると、再びそのような関数が得られます。追加 $x + y$ はどちらの形式でもありません。 @sec:prec-recursion の 2 番目のルールはループです。

## 規約

クラスの関数はさまざまな方法で構築できますが、アルゴリズムは関数ではなく方法です。そこで、ウェイに名前を付けます。 *用語* は有限ツリーです。リーフは $\operatorname{zero}$、$\operatorname{succ}$、または射影 $\operatorname{proj}^k_i$ で、内部ノードはルールをその子に適用します。各項にはアリティ、つまりそれが示す関数の引数の数があり、ノードはその子のアリティがルールに適合する場合にのみ適切に形成されます。合成の場合、子 $g, f_1, \dots, f_l$ にはアリティ $l, k, \dots, k$ が必要です。

Go パッケージは、関数 `Zero`、`Succ`、`Proj`、`Comp`、`Rec`、および `Rec0` によって構築された、種類と子のリストを含む構造体として用語を格納します。用語が正しく形成されていない場合、メソッド `Arity` は $-1$ を返します。項は記号の有限リストであるため、第 1 章のプログラムが @prop:rgm-numbering にあったように、番号を付けることができます。 @sec:prec-diagonal はナンバリングを使用します。

::: check chk:prec-initial
1. 初期関数の構成として、関数 $(x, y, z) \mapsto y$ と 2 つの引数の定数 $2$ を記述します。
2. $h = \operatorname{succ} \circ (\operatorname{succ} \circ \operatorname{proj}^2_2)$ にしましょう。 $h(5, 7)$とは何ですか?
3. $(x, y) \mapsto x + y$ が初期機能から合成のみで構築されないのはなぜですか?
:::
