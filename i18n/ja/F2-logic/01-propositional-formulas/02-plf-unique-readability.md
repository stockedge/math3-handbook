---
title: フォーメーションツリーと独特の可読性
---

$p \wedge q \vee r$ を括弧なしで記述します。これは、$((p \wedge q) \vee r)$ または $(p \wedge (q \vee r))$ を意味する場合があり、$p$ が 0 で $r$ が 1 の場合、これら 2 つの式は異なる値をとります。1 つ目は 1、2 つ目は 0 です。1 つの文字列が 2 つの意味を持つ言語は、ロジックには役に立ちません。 @def:plf-formula のかっこはこれを防ぐためにあります。このセクションでは、各式が正確に 1 つの方法で読み取れることを証明します。

## 形成ツリー

数式の読み方はツリーです。ルートには最後に適用された接続詞が保持され、その下のサブツリーは部分の読み取り値です。

::: definition def:plf-formation-tree (フォーメーションツリー)
**形成ツリー**は、次のように各ノードにラベルがあり、その子が左から右の順序で配置される有限ルート ツリーです。リーフは変数または $\bot$ によってラベル付けされます。 $\neg$ というラベルの付いたノードには 1 つの子があります。バイナリ接続子でラベル付けされたノードには、左と右の 2 つの子があります。 *ツリーの文字列*は下から上に定義されます。葉にはラベルが付けられます。文字列 $\psi$ を持つ子を持つノード $\neg$ は $\neg \psi$ を与え、文字列 $\psi$ および $\chi$ を持つ子を持つノード $\circ$ は $(\psi \circ \chi)$ を与えます。
:::

::: lean def:plf-formation-tree
:::

形成ツリーの文字列は式です。各式は、何らかの形成ツリーの文字列です。構築シーケンスに従い、以前の文字列のツリーから各文字列のツリーを構築します。 @fig:plf-opening は $((p \wedge q) \to \neg r)$ のツリーを示します。問題は、式が 2 つの異なるツリーの文字列になり得るかどうかです。括弧がなければ、$p \wedge q \vee r$ の 2 つの読み取り値は、そのような 2 つのツリーになります。彼らにとって、こんなことは起こりえない。

## 括弧の数を数える

文字列 $\sigma$ の場合、$c(\sigma)$ を $\sigma$ の左括弧の数から右括弧の数を引いたものとします。数式を左から右に読み、この数を記録します。 @fig:plf-parenthesis-count は数式に沿ってカウントを表示します。

::: figure fig:plf-parenthesis-count {fig=f2-plf-parenthesis-count width=0.95}
$((p \wedge q) \to \neg (r \vee p))$ に沿った左括弧から右括弧を引いた数 $c$。各シンボル上の線の高さは、そのシンボルで終わる最初のセグメントの数です。カウントは、最後のシンボルが 0 になるまで 1 以上を維持します。
:::

::: lemma lem:plf-parenthesis-count (括弧の数)
$\varphi$を式とします。次に:

1. $c(\varphi) = 0$;
2. $\varphi$ の空ではない適切な各初期セグメント $\tau$ は、$c(\tau) > 0$ を持つか、シンボル $\neg$ のみで構成されます。
:::

::: proof
$\varphi$ (@thm:strong-induction) の長さに関する強い帰納法によって、すべての式に対する両方の主張を証明します。したがって、$\varphi$ を式とし、すべての短い式に対して両方の主張を仮定します。請求項 2 のいずれの場合も、$c(\tau) \geq 0$ であることに注意してください。 @lem:plf-forms には 3 つのケースがあります。

$\varphi$ が変数または $\bot$ の場合、$c(\varphi) = 0$、および $\varphi$ の長さは 1 であるため、空ではない適切な初期セグメントはありません。

$\varphi = \neg \psi$の場合は$c(\varphi) = c(\psi) = 0$。 $\varphi$ の空ではない適切な初期セグメントは、$\neg$、または $\psi$ の空ではない適切な初期セグメントである $\tau$ を伴う $\neg \tau$ です。 2 番目のケースでは、$\psi$ の仮説により、$\tau$ は $c(\tau) > 0$ を持つか、$\neg$ のみで構成されます。同じことが$\neg \tau$にも当てはまります。

$\varphi = (\psi \circ \chi)$の場合は$c(\varphi) = 1 + c(\psi) + c(\chi) - 1 = 0$。 $\varphi$ の空ではない適切な初期セグメントは、次のいずれかです。
$$ (, \quad (\tau, \quad (\psi, \quad (\psi \circ, \quad (\psi \circ \tau', \quad (\psi \circ \chi , $$
ここで、$\tau$ と $\tau'$ は、$\psi$ と $\chi$ の空ではない適切な初期セグメントです。それらのカウントは $1$、$1 + c(\tau)$、$1$、$1$、$1 + c(\tau')$、$1$ で、$c(\tau) \geq 0$ と $c(\tau') \geq 0$ なので、これらはそれぞれ少なくとも 1 です。
:::

::: corollary cor:plf-no-prefix (式はなくても別の式が始まる)
数式の適切な最初のセグメントは数式ではありません。
:::

::: proof
構築シーケンスには空の文字列がないため、空の文字列は式ではありません。 $\neg$ のみで構成される文字列は数式ではありません。 @lem:plf-forms では、$\neg \psi$ と同じ種類の短い式 $\psi$ になり、長さの帰納法により、これは空の文字列で終わります。ここで、$\tau$ を空ではない数式の適切な初期セグメントとします。 @lem:plf-parenthesis-count、$c(\tau) > 0$または$\tau$は$\neg$のみで構成されます。最初のケースでは、各式のカウントが 0 であるため、$\tau$ は式ではありません。2 番目のケースでも、式ではありません。
:::

::: lean cor:plf-no-prefix
:::

## 独特の読みやすさ

::: theorem thm:plf-unique-readability (独特の読みやすさ)
各式 $\varphi$ は、@lem:plf-forms の 4 つの形式のいずれかになります。さらに:

1. $\varphi = \neg \psi$ の場合、式 $\psi$ は一意です。
2. $\varphi = (\psi \circ \chi)$ の場合、式 $\psi$ と $\chi$、およびバイナリ結合 $\circ$ は一意です。
:::

::: proof
$\varphi$の最初の記号で形が決まります。 $\neg \psi$ 形式の式は $\neg$ で始まります。 $(\psi \circ \chi)$ 形式の 1 つは左括弧で始まります。原子式は変数または $\bot$ です。したがって、2 つの形式を持つ式はありません。

$\varphi = \neg \psi$ の場合、$\psi$ は最初のシンボルが削除された $\varphi$ であるため、一意になります。

式 $\psi, \chi, \psi', \chi'$ と二項接続詞 $\circ, \circ'$ を使用して $\varphi = (\psi \circ \chi) = (\psi' \circ' \chi')$ とします。最初の記号を削除します。次に、式 $\psi$ と $\psi'$ はどちらも $\varphi$ の 2 番目のシンボルから始まるため、一方が他方の最初のセグメントになります。 @cor:plf-no-prefix では、どちらももう一方の適切な初期セグメントではないため、$\psi = \psi'$ になります。次の記号は $\circ = \circ'$ を示します。残るのは $\chi)$ と $\chi')$ なので、$\chi = \chi'$ になります。
:::

::: lean thm:plf-unique-readability
:::

アトミックではない式の形式は、その *主要接続詞* を与えます: $\neg \psi$ の場合は $\neg$、$(\psi \circ \chi)$ の場合は $\circ$。この定理は、主要な接続詞と部分が明確に定義されていることを示しています。

::: corollary cor:plf-unique-tree (式ごとに 1 つのツリー)
各式は、正確に 1 つのフォーメーション ツリーの文字列です。
:::

::: proof
$\varphi$の長さの強力な誘導によって。 $\varphi$ がアトミックの場合、ツリーは $\varphi$ というラベルが付いた 1 つのリーフになります。 $\varphi = \neg \psi$ の場合、$\varphi$ のツリーのルートには $\neg$ というラベルがあり、そのサブツリーは $\psi$ のツリーになります。 @thm:plf-unique-readability によると、$\psi$ は一意であり、仮説によれば、ツリーは 1 つあります。 $(\psi \circ \chi)$ の場合も 2 つのサブツリーと同じです。
:::

::: lean cor:plf-unique-tree
:::

したがって、フォーミュラの*形成ツリーについて話すことができます。これからは、コメントなしで式とそのツリーの間を渡します。これは、**独自の読みやすさ**という特性が数式に当てはまる意味であり、各数式には 1 つのツリーがあります。

## プログラムで数式を読み取る

@thm:plf-unique-readability の証明もアルゴリズムです。式を左から右に読み取り、次の記号が常に何を行うかを決定します。

::: algorithm alg:plf-parse (数式を読む)
1. 次のように、次の記号から始まる数式を読み取ります。
2. |シンボルが変数または $\bot$ の場合: そのラベルを持つリーフを返します
3. |シンボルが $\neg$ の場合: 式 $\psi$ を読み取り、$\psi$ 上のツリー $\neg$ を返します。
4. |シンボルが $($ の場合: 式 $\psi$、バイナリ結合 $\circ$、式 $\chi$、およびシンボル $)$ を読み取ります。 $\psi$ および $\chi$ 上のツリー $\circ$ を返します
5. |それ以外の場合: 停止して、文字列が数式ではないことを報告します。
6. アウターリード後、シンボルが残っていないことを確認します
:::

文字列が数式の場合、アルゴリズムはそのツリーを返します。帰納的な読み取りごとに、指定された場所から始まる数式が返されます。@cor:plf-no-prefix によれば、そこから始まる数式は短くも長くもならないため、どの選択も間違いではありません。各シンボルは 1 回読み取られるため、時間は文字列の長さに比例します。文法の各部分に対して 1 回の再帰呼び出しによって、次の記号から何を行うかを決定する方法は、再帰降下と呼ばれます。

プログラム例/F2/式は @alg:plf-parse の後に続きます。これはメソッド `formula` の本体で、1 つの式を読み取ります。 `p.next()` は次のシンボルを与えます。

```go file=examples/F2/formula/formula.go region=parse
t, ok := p.next()
if !ok {
    return nil, fmt.Errorf("formula: the string ends inside a formula")
}
switch {
case isVar(t):
    return V(t), nil
case t == "⊥":
    return Falsum(), nil
case t == "¬":
    a, err := p.formula()
    if err != nil {
        return nil, err
    }
    return Neg(a), nil
case t == "(":
    a, err := p.formula()
    if err != nil {
        return nil, err
    }
    c, _ := p.next()
    k, ok := binary[c]
    if !ok {
        return nil, fmt.Errorf("formula: a binary connective is missing at symbol %d", p.pos)
    }
    b, err := p.formula()
    if err != nil {
        return nil, err
    }
    if r, _ := p.next(); r != ")" {
        return nil, fmt.Errorf("formula: ) is missing at symbol %d", p.pos)
    }
    return Binary(k, a, b), nil
}
return nil, fmt.Errorf("formula: no formula starts with %q", t)
```

また、パッケージはツリーを文字列として出力し、そのテストは、大規模なテスト セットの各式について、読み取りと出力によって入力が返されることを確認します。

## ポーランド語表記

括弧は、独自の読みやすさを実現する 1 つの方法です。 Jan Łukasiewicz は、接続詞をその部分の前に書き、括弧を省略するという別の方法を見つけました。数式の *ポーランド語形式* は、そのツリーから定義されます。原子式は独自のポーランド語形式です。 $\neg \psi$ のポーランド語形式は、$\neg$ の後に $\psi$ の形式が続き、$(\psi \circ \chi)$ のポーランド語形式は $\circ$ の後に $\psi$ と $\chi$ の形式が続きます。これは、ツリーのラベルを事前順序でリストします。各ノードはその子の前に、左側のサブツリーは右側のサブツリーの前になります。

::: example ex:plf-polish (ポリッシュフォーム)
$((p \to q) \to (\neg p \vee r))$ のポーランド語形式は $\to \to p q \vee \neg p r$ です。 @fig:plf-polish は、各ノードが事前順序で番号付けされたツリーを示します。ポーランド語形式では、ラベルがその順序でリストされます。 $p \wedge q \vee r$ の 2 つの読み方のポーランド語形式は、$\vee \wedge p q r$ と $\wedge p \vee q r$ で、2 つの異なる文字列です。
:::

::: figure fig:plf-polish {fig=f2-plf-polish width=0.95}
事前順序で番号付けされたノードを持つ $((p \to q) \to (\neg p \vee r))$ のツリー。ポーランド語形式 $\to \to p q \vee \neg p r$ では、ラベルがこの順序でリストされており、括弧は必要ありません。
:::

ポーランド語表記も独特の可読性を備えています (@exr:plf-polish)。ポーランド語の文字列を読み取るには、各変数と $\bot$ に重み $1$、$\neg$ に重み $0$、各バイナリ結合に重み $-1$ を与えます。文字列は、合計の重みが 1 であり、空ではない適切な初期セグメントの重みが最大でも 0 である場合、正確に数式のポーランド語形式になります。 Go パッケージは、ステップ 4 でチェックする括弧なしで、同じ再帰降下によってポーランド語の文字列を読み取ります。

::: check chk:plf-unique-readability
1. $(\neg (p \vee q) \leftrightarrow (\neg p \wedge \neg q))$ の形成ツリーを描き、その主接続詞を与えます。
2. $(\neg (p \to q) \vee p)$ の各初期セグメント $\tau$ の $c(\tau)$ を計算します。
3. $((p \wedge q) \to \neg r)$ をポーランド語形式で書き込み、$\leftrightarrow \neg p \vee q \neg r$ を通常の形式に戻します。
:::
