---
title: Why types
---

This section says what goes wrong in the untyped calculus when it is read as a logic, and how a type on each term stops it. It ends with the type checker of F4, read as three rules.

## Self-application

第 1 章では、どの用語もどの用語にも適用できます。 $\lambda x.x x$ のように項をそれ自体に適用することができ、これにより項 $\Omega = (\lambda x.x x)(\lambda x.x x)$ が得られます。これは 1 ステップでそれ自体に帰着するため、正規形 (@prop:ulc-omega) はありません。また、固定小数点コンビネータ $Y = \lambda f.(\lambda x.f(x x))(\lambda x.f(x x))$ と、各項 $F$ の $Y F =_\beta F(Y F)$ も与えられます。第 1 章の終わりにあるリンク セクションでは、$Y$ を使用して再帰によって関数を定義したため、型なしの微積分はすべての計算可能な関数を計算します。その代償として、一部の項は正規形を持たず、アルゴリズムがどの項を決定するかが決定されないということになります。

ロジックの場合、価格は高くなります。 Church built his system of 1932 on the λ-calculus [@church1932]: a formula was a term, and the conversion of terms was one of the rules of proof. With $Y$, every term $F$ has a fixed point $X = Y F$ with $X =_\beta F X$. $F$ の場合は、否定を表す用語を考えてみましょう。 Then $X$ is a formula that is convertible to its own negation, as the sentence "this sentence is false" is. With the usual rules for negation this gives a contradiction.チャーチはこの議論を回避するために否定のルールを制限しましたが、クLeanとロッサーは 1935 年に彼のシステムからより長い [@kleenerosser1935] を使って矛盾を導き出しました。 Curry found a shorter argument in 1942 that needs no negation [@curry1942].任意の式 $A$ に対する $F = \lambda x.(x \to A)$ を使用すると、固定小数点 $X$ は $X \to A$ に変換可能であり、含意規則自体により $A$ の証明が得られます。 In each of these arguments a term is applied to itself, through $Y$.

## 治療法

1940 年のチャーチの答えは、タイプ [@church1940] の単純な理論でした。各用語にはタイプがあり、タイプ $A \to B$ の用語 $M$ は、タイプ $A$ の用語 $N$ にのみ適用できます。 then $M N$ has type $B$. The term $x x$ is then not allowed. $x$ のタイプが $A$ の場合、最初の $x$ のタイプは $A' \to B$ で、2 番目の $x$ のタイプは $A'$ である必要があります。つまり、$A = A' \to B$ と $A' = A$、次に $A = A \to B$ になります。型は有限の木であり、木 $A \to B$ は木 $A$ を固有部分として持つので、等しくなることはありません。したがって、$\lambda x.x x$、$\Omega$、および $Y$ には型がなく、上記のパラドックスの証明を書くことはできません。

微積分はすべての計算可能な関数を計算する能力を失い、代わりに定理を獲得します。つまり、型付き項のすべての縮約が停止します。これが @sec:stlc-tait の強力な正規化定理であり、型付き微積分がロジックとして機能できる理由です。第 3 章では、型付けされた用語を証明として読み、リダクションを証明からの迂回路の削除として読みます。正規化では、すべての証明は直接的な形式に置き換えることができ、偽の公式には直接的な証明がないと述べます。

コンビネータを使ったカリーは、1934 年 [@curry1934] に自分のコンビネータに型を与えていました。彼のタイプは型なしの用語に割り当てられており、用語にはそれらの多くが含まれる可能性があります。アイデンティティ $\lambda x.x$ は、すべてのタイプ $A$ に対してタイプ $A \to A$ を持ちます。 Church は、$\lambda x{:}A.x$ のように、各束縛変数の型を項に書き込んだため、彼の各項には最大でも 1 つの型があります。 2 つのスタイルは、@sec:stlc-rules の半分です。

## ルールとしての型チェック

F4 の @alg:typ-type-check は、自由変数の型を与えるコンテキストで、`fun (x : A) => b` とアプリケーションで書かれたLeanの項の型を見つけます。 3つのケースがあります。変数はコンテキストから型を取得します。 $x : A$ がコンテキストに追加されたときに $b$ のタイプが $B$ である場合、用語 `fun (x : A) => b` のタイプは $A \to B$ になります。 $f$ のタイプが $A \to B$ で、$u$ のタイプが $A$ である場合、アプリケーション $f\,u$ のタイプは $B$ になります。それぞれのケースでは、用語の各部分についてのステートメントの後に「この文脈ではこの用語がこのタイプを持つ」というステートメントがいつ続くかを示しています。 3 つのケースは、線の上に記述があり、その下に結論がある推論規則として書かれており、F2 が数式に使用する種類の小さな自然演繹システムです。 @fig:stlc-opening が示すように、その導出はツリーであり、その定理はこれらのツリーに対する帰納法によって証明されます。 @sec:stlc-rules はルールを書き留めます。
